package dev

import (
	"context"
	_ "embed"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/tailwind"
)

//go:embed client.js
var clientJS []byte

//go:embed refresh.js
var refreshJS string

type message struct {
	Type    string `json:"type"` // update, css, reload, error
	ID      string `json:"id,omitempty"`
	Message string `json:"message,omitempty"`
}

// hub holds the pages connected for HMR.
type hub struct {
	log *slog.Logger

	mu    sync.Mutex
	conns map[*websocket.Conn]bool
}

func (h *hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil) // rejects other origins
	if err != nil {
		return // Accept has answered the request
	}
	h.add(conn)
	defer h.remove(conn)
	<-conn.CloseRead(r.Context()).Done()
}

func (h *hub) add(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns[conn] = true
}

func (h *hub) remove(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, conn)
}

func (h *hub) send(ctx context.Context, m message) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for conn := range h.conns {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		if err := wsjson.Write(ctx, conn, m); err != nil {
			h.log.Warn("hmr: send failed", "err", err)
		}
		cancel()
	}
}

// withHotContext gives a module the import.meta.hot that its code expects.
func withHotContext(id, code string) string {
	if !strings.Contains(code, "import.meta.hot") {
		return code
	}
	return `import { createHotContext as __udoneHot } from "/@udone/client";` +
		`import.meta.hot = __udoneHot(` + quote(id) + `);` + code
}

// quote renders s as a JavaScript string literal.
func quote(s string) string {
	b, _ := json.Marshal(s) // not actionable: a string always marshals
	return string(b)
}

// watch polls src/ and reports what changed until ctx is done. File system
// notifications would be quicker and cheaper.
func (s *server) watch(ctx context.Context) {
	modified := map[string]time.Time{}
	broken := false // the last refresh failed, so the page may be stale
	for first := true; ; first = false {
		err := fs.WalkDir(s.app, "src", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			// Editors save through temporary files; only react to sources.
			if ext := path.Ext(name); ext != ".css" && ext != ".js" && !importmap.Compiled(ext) {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if info.ModTime().Equal(modified[name]) {
				return nil
			}
			modified[name] = info.ModTime()
			if first {
				return nil
			}
			m := s.change(ctx, name)
			if path.Ext(name) != ".css" && m.Type != "error" {
				// A page cannot gain import map entries, so it is reloaded.
				switch updated, err := s.imports.refresh(ctx); {
				case err != nil:
					s.log.Error("hmr: import map", "err", err)
					m, broken = message{Type: "error", Message: err.Error()}, true
				case updated || broken:
					s.log.Info("hmr: reload")
					m, broken = message{Type: "reload"}, false
				}
			}
			s.clients.send(ctx, m)
			// Tailwind's CSS holds the classes the sources use, so any change
			// to them can change it. A reload fetches it anyway.
			if s.styles != nil && (m.Type == "update" || m.Type == "css") {
				for _, id := range s.tailwindSheets() {
					if id != m.ID {
						s.clients.send(ctx, message{Type: "css", ID: id})
					}
				}
			}
			return nil
		})
		if err != nil {
			s.log.Debug("watch", "err", err) // editors briefly rename files
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// tailwindSheets lists the style sheets under src that Tailwind compiles, as
// the page names them.
func (s *server) tailwindSheets() []string {
	var ids []string
	err := fs.WalkDir(s.app, "src", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(name) != ".css" {
			return err
		}
		content, err := fs.ReadFile(s.app, name)
		if err == nil && tailwind.Uses(content) {
			ids = append(ids, "/"+name)
		}
		return err
	})
	if err != nil {
		s.log.Debug("tailwind", "err", err) // editors briefly rename files
	}
	return ids
}

func (s *server) change(ctx context.Context, name string) message {
	start := time.Now()
	id := "/" + name
	switch ext := path.Ext(name); {
	case ext == ".css":
		s.log.Info("hmr: css", "id", id)
		return message{Type: "css", ID: id}
	case (ext == ".js" || ext == ".mjs") && strings.HasPrefix(name, "src/"):
		if source, err := fs.ReadFile(s.app, name); err == nil {
			if _, err := s.compat.Rewrite(s.appDir, name, string(source), false); err != nil {
				s.log.Error("hmr: import", "id", id, "err", err)
				return message{Type: "error", ID: id, Message: id + "\n" + err.Error()}
			}
		}
	case importmap.Compiled(ext):
		source, err := fs.ReadFile(s.app, name)
		if err != nil {
			return message{Type: "reload"}
		}
		code, err := s.c.Compile(ctx, path.Base(name), source)
		if err == nil {
			// For its errors, which the page then shows.
			_, err = s.compat.Rewrite(s.appDir, name, code, false)
		}
		if err != nil {
			s.log.Error("hmr: compile", "id", id, "err", err)
			return message{Type: "error", ID: id, Message: id + "\n" + err.Error()}
		}
		if strings.Contains(code, "import.meta.hot") {
			s.log.Info("hmr: update", "id", id, "took", time.Since(start).Round(time.Millisecond))
			return message{Type: "update", ID: id}
		}
	}
	s.log.Info("hmr: reload", "id", id)
	return message{Type: "reload"}
}
