// Package assets sends the files in public the way a browser can keep them.
package assets

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.laravel.com/web"
)

// built is where Vite puts its files. Their names change with their content.
const built = "/build/assets/"

var types = map[string]string{
	".js":          "text/javascript; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".webmanifest": "application/manifest+json", // Alpine does not know this type
}

// Files answers with the compressed copy of a built file, which the Docker image has
// next to it, and says how long each file may be kept.
type Files struct {
	Dir string
}

func (f Files) Handle(r *web.Request, next web.Next) *web.Response {
	name := r.URL.Path
	kind, known := types[path.Ext(name)]
	res := f.compressed(r, name)
	if res == nil {
		if res = next(r); res.Status >= http.StatusBadRequest {
			return res
		}
	}
	switch {
	case strings.HasPrefix(name, built):
		res.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
	case known || path.Ext(name) != "" && !strings.HasPrefix(name, "/api/"):
		res.Header.Set("Cache-Control", "no-cache")
	}
	if known {
		res.Header.Set("Content-Type", kind)
	}
	return res
}

func (f Files) compressed(r *web.Request, name string) *web.Response {
	if !strings.HasPrefix(name, built) || path.Clean(name) != name || strings.ContainsAny(name, "\\\x00") ||
		r.Method != http.MethodGet || !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		return nil
	}
	file := filepath.Join(f.Dir, filepath.FromSlash(name)+".gz")
	if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
		return nil
	}
	return web.File(file).WithHeader("Content-Encoding", "gzip").WithHeader("Vary", "Accept-Encoding")
}
