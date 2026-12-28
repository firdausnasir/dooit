// Package compress makes answers smaller.
package compress

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"path"
	"strings"
	"sync"

	"go.laravel.com/web"
)

var gzips = sync.Pool{New: func() any { return gzip.NewWriter(nil) }}

// Pictures and fonts are already compressed.
var compressible = map[string]bool{"": true, ".html": true, ".js": true, ".css": true, ".svg": true, ".webmanifest": true}

// Gzip shrinks text answers, which matters on a phone away from home. Downloads
// are streamed and stay as they are.
type Gzip struct{}

func (Gzip) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if !compressible[path.Ext(r.URL.Path)] {
		return res
	}
	res.Header.Add("Vary", "Accept-Encoding")
	if len(res.Body) == 0 || r.Method == http.MethodHead || !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		return res
	}
	var small bytes.Buffer
	zip := gzips.Get().(*gzip.Writer)
	defer gzips.Put(zip)
	zip.Reset(&small)
	zip.Write(res.Body) // a buffer does not fail
	zip.Close()
	res.Body = small.Bytes()
	res.Header.Set("Content-Encoding", "gzip")
	return res
}
