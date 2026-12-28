package main

import (
	"compress/gzip"
	"net/http"
	"path"
	"strings"
	"sync"
)

var gzips = sync.Pool{New: func() any { return gzip.NewWriter(nil) }}

// Pictures and fonts are already compressed.
var compressible = map[string]bool{"": true, ".html": true, ".js": true, ".css": true, ".svg": true, ".webmanifest": true}

// compressed shrinks text answers, which matters on a phone away from home.
func compressed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !compressible[path.Ext(r.URL.Path)] {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Add("Vary", "Accept-Encoding")
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		r.Header.Del("Range") // a range would count compressed bytes
		g := &gzipWriter{ResponseWriter: w}
		defer g.close()
		next.ServeHTTP(g, r)
	})
}

// gzipWriter starts compressing at the first byte, so an empty answer stays empty.
type gzipWriter struct {
	http.ResponseWriter
	zip    *gzip.Writer
	status int
}

func (g *gzipWriter) WriteHeader(status int) {
	if g.status == 0 {
		g.status = status
	}
}

func (g *gzipWriter) Write(b []byte) (int, error) {
	if g.zip == nil {
		h := g.Header()
		if h.Get("Content-Type") == "" {
			h.Set("Content-Type", http.DetectContentType(b))
		}
		h.Del("Content-Length")
		h.Set("Content-Encoding", "gzip")
		g.ResponseWriter.WriteHeader(max(g.status, http.StatusOK))
		g.zip = gzips.Get().(*gzip.Writer)
		g.zip.Reset(g.ResponseWriter)
	}
	return g.zip.Write(b)
}

func (g *gzipWriter) close() {
	if g.zip != nil {
		g.zip.Close()
		gzips.Put(g.zip)
	} else if g.status != 0 {
		g.ResponseWriter.WriteHeader(g.status)
	}
}
