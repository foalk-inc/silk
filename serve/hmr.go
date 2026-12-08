package main

import (
	"context"
	_ "embed"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

//go:embed client.js
var clientJS []byte

type message struct {
	Type    string `json:"type"` // update, css, reload, error
	ID      string `json:"id,omitempty"`
	Message string `json:"message,omitempty"`
}

type hub struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]bool
}

func (h *hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil) // rejects other origins
	if err != nil {
		return
	}
	h.mu.Lock()
	h.conns[conn] = true
	h.mu.Unlock()
	<-conn.CloseRead(r.Context()).Done()
	h.mu.Lock()
	delete(h.conns, conn)
	h.mu.Unlock()
}

func (h *hub) send(m message) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for conn := range h.conns {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		if err := wsjson.Write(ctx, conn, m); err != nil {
			log.Printf("hmr: %v", err)
		}
		cancel()
	}
}

// withHotContext gives a module the import.meta.hot that its code expects.
func withHotContext(id, code string) string {
	if !strings.Contains(code, "import.meta.hot") {
		return code
	}
	return `import { createHotContext as __silkHot } from "/@silk/client";` +
		`import.meta.hot = __silkHot(` + quote(id) + `);` + code
}

// watch polls src/ and reports what changed. Spike only: a real server
// would use file system notifications.
func watch(app fs.FS, h *helper, clients *hub, refresh func() (bool, error)) {
	modified := map[string]time.Time{}
	broken := false // the last refresh failed, so the page may be stale
	for first := true; ; first = false {
		err := fs.WalkDir(app, "src", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			// Editors save through temporary files; only react to sources.
			if ext := path.Ext(name); ext != ".tsx" && ext != ".css" {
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
			m := change(app, h, name)
			if path.Ext(name) == ".tsx" && m.Type != "error" {
				// A page cannot gain import map entries, so it is reloaded.
				switch updated, err := refresh(); {
				case err != nil:
					log.Printf("hmr: %v", err)
					m, broken = message{Type: "error", Message: err.Error()}, true
				case updated || broken:
					log.Printf("hmr: reload")
					m, broken = message{Type: "reload"}, false
				}
			}
			clients.send(m)
			return nil
		})
		if err != nil {
			log.Printf("watch: %v", err) // editors briefly rename files
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func change(app fs.FS, h *helper, name string) message {
	start := time.Now()
	id := "/" + name
	switch path.Ext(name) {
	case ".css":
		log.Printf("hmr: css %s", id)
		return message{Type: "css", ID: id}
	case ".tsx":
		source, err := fs.ReadFile(app, name)
		if err != nil {
			return message{Type: "reload"}
		}
		code, err := h.compile(path.Base(name), source)
		if err != nil {
			log.Printf("hmr: error in %s: %v", id, err)
			return message{Type: "error", ID: id, Message: id + "\n" + err.Error()}
		}
		if strings.Contains(code, "import.meta.hot") {
			log.Printf("hmr: update %s (compiled in %v)", id, time.Since(start).Round(time.Millisecond))
			return message{Type: "update", ID: id}
		}
	}
	log.Printf("hmr: reload for %s", id)
	return message{Type: "reload"}
}
