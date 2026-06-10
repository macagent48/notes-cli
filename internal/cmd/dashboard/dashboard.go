// Package dashboard implements `notes dashboard`: a local web UI backed by
// a JSON API, with all assets embedded so it works fully offline.
package dashboard

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

//go:embed assets
var assetsFS embed.FS

// Handler serves the dashboard UI and JSON API for the given store.
func Handler(s *note.Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/notes", func(w http.ResponseWriter, r *http.Request) {
		notes, err := s.List()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tag := r.URL.Query().Get("tag")
		q := strings.ToLower(r.URL.Query().Get("q"))
		out := []*note.Note{}
		for _, n := range notes {
			if tag != "" && !hasTag(n, tag) {
				continue
			}
			if q != "" {
				haystack := strings.ToLower(n.Title + "\n" + n.Body + "\n" + strings.Join(n.Tags, "\n"))
				if !strings.Contains(haystack, q) {
					continue
				}
			}
			c := *n
			c.Body = "" // metadata only; the UI fetches bodies individually
			out = append(out, &c)
		}
		writeJSON(w, out)
	})

	mux.HandleFunc("GET /api/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		n, err := s.Load(r.PathValue("id"))
		if err != nil {
			http.Error(w, "note not found", http.StatusNotFound)
			return
		}
		writeJSON(w, n)
	})

	mux.HandleFunc("PUT /api/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		n, err := s.Load(r.PathValue("id"))
		if err != nil {
			http.Error(w, "note not found", http.StatusNotFound)
			return
		}
		var in struct {
			Title string   `json:"title"`
			Tags  []string `json:"tags"`
			Body  string   `json:"body"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "bad JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		if in.Title != "" {
			n.Title = in.Title
		}
		n.Tags = in.Tags
		n.Body = in.Body
		n.Updated = time.Now().UTC().Truncate(time.Second)
		if err := s.Save(n); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, n)
	})

	mux.HandleFunc("DELETE /api/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := s.Delete(id); err != nil {
			http.Error(w, "note not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]string{"deleted": id})
	})

	mux.Handle("GET /assets/", http.FileServerFS(assetsFS))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		data, err := assetsFS.ReadFile("assets/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})

	return mux
}

func hasTag(n *note.Note, tag string) bool {
	for _, t := range n.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// Run starts the dashboard server. Usage: notes dashboard [--addr host:port].
func Run(args []string, _ io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("dashboard", flag.ContinueOnError)
	fs.SetOutput(stdout)
	addr := fs.String("addr", "127.0.0.1:8765", "address to listen on")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Usage: notes dashboard [--addr host:port]")
		fmt.Fprintln(stdout, "Serve the local web dashboard (works fully offline).")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir, err := note.Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "notes dashboard: http://%s (notes in %s)\n", *addr, dir)
	return http.ListenAndServe(*addr, Handler(note.Open(dir)))
}
