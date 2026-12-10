// Package npm resolves npm packages against js.lock and the registry, and
// fetches their verified archives, without Node or node_modules.
package npm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Registry is the public npm registry.
const Registry = "https://registry.npmjs.org/"

// Package is one resolved package version.
type Package struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Dist    struct {
		Tarball   string `json:"tarball"`
		Integrity string `json:"integrity"`
	} `json:"dist"`
}

type resolver interface {
	Resolve(ctx context.Context, request []byte) ([]byte, error)
}

// Client talks to one registry.
type Client struct {
	registry string
	resolver resolver
	minAge   time.Duration // versions published more recently are ignored
	http     *http.Client
	log      *slog.Logger
	// unpacking is held by Fetch and FetchTypes: dev may call them from two
	// goroutines at once, which would unpack into one directory.
	unpacking sync.Mutex
}

// NewClient returns a client for registry (ending in "/") that resolves with
// r and ignores versions younger than minAge; 0 allows any.
func NewClient(registry string, r resolver, minAge time.Duration, log *slog.Logger) *Client {
	return &Client{
		registry: registry, resolver: r, minAge: minAge,
		http: &http.Client{Timeout: 2 * time.Minute}, log: log,
	}
}

// Resolve returns the packages that satisfy reqs ("name@range") and the
// js.lock content for them. The registry is only contacted when lock does not
// already satisfy reqs; frozen forbids that.
func (c *Client) Resolve(ctx context.Context, reqs []string, lock []byte, frozen bool) ([]Package, []byte, error) {
	if reqs == nil {
		reqs = []string{} // no dependencies: the resolver expects a list, not null
	}
	input := map[string]any{"reqs": reqs, "frozen": frozen}
	if lock != nil {
		input["lock"] = string(lock)
	}
	accept := "application/vnd.npm.install-v1+json"
	if c.minAge > 0 {
		input["publishedBefore"] = time.Now().Add(-c.minAge).UTC().Format(time.RFC3339)
		accept = "application/json" // only the full document has publish times
	}
	packuments := map[string]json.RawMessage{}
	for round := 1; ; round++ {
		input["packuments"] = packuments
		request, err := json.Marshal(input)
		if err != nil {
			return nil, nil, err
		}
		response, err := c.resolver.Resolve(ctx, request)
		if err != nil {
			return nil, nil, err
		}
		var result struct {
			Missing  []string  `json:"missing"`
			Packages []Package `json:"packages"`
			Lock     string    `json:"lock"`
		}
		if err := json.Unmarshal(response, &result); err != nil {
			return nil, nil, err
		}
		if len(result.Missing) == 0 {
			c.log.Info("resolved", "packages", len(result.Packages), "rounds", round, "documents", len(packuments))
			return result.Packages, []byte(result.Lock), nil
		}
		for _, name := range result.Missing {
			if _, ok := packuments[name]; ok {
				return nil, nil, fmt.Errorf("resolver asked for %s twice", name)
			}
			body, err := c.get(ctx, c.registry+strings.Replace(name, "/", "%2f", 1), accept)
			if err != nil {
				return nil, nil, err
			}
			packuments[name] = body
		}
	}
}

// get retries what may succeed when asked again: network errors, 5xx and 429.
func (c *Client) get(ctx context.Context, url, accept string) ([]byte, error) {
	var last error
	for attempt := range 5 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt) * time.Second):
		}
		body, status, err := c.getOnce(ctx, url, accept)
		if err == nil && status == http.StatusOK {
			return body, nil
		}
		if err != nil {
			last = fmt.Errorf("GET %s: %w", url, err)
			continue
		}
		last = fmt.Errorf("GET %s: %d %s", url, status, http.StatusText(status))
		if status >= 400 && status < 500 && status != http.StatusTooManyRequests {
			return nil, last // asking again gives the same answer
		}
	}
	return nil, last
}

func (c *Client) getOnce(ctx context.Context, url, accept string) (body []byte, status int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", accept)
	res, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		if closeErr := res.Body.Close(); err == nil {
			err = closeErr
		}
	}()
	body, err = io.ReadAll(res.Body)
	return body, res.StatusCode, err
}
