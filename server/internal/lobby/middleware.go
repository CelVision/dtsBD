package lobby

import (
	"compress/gzip"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

var viteHashedAssetPattern = regexp.MustCompile(`^.+-[A-Za-z0-9_-]{8}\.(js|css)$`)

var gzipWriterPool = sync.Pool{
	New: func() any {
		return gzip.NewWriter(io.Discard)
	},
}

func withCacheControl(h http.Handler, header string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && header != "" {
			w.Header().Set("Cache-Control", header)
		}
		h.ServeHTTP(w, r)
	})
}

func cacheControlForWebPath(cleanPath string) string {
	slashed := filepath.ToSlash(cleanPath)
	slashed = strings.TrimPrefix(slashed, "./")
	if slashed == "" || slashed == "." || slashed == "index.html" {
		return "no-cache"
	}
	if strings.HasPrefix(slashed, "assets/") {
		base := path.Base(slashed)
		if viteHashedAssetPattern.MatchString(base) {
			return "public, max-age=31536000, immutable"
		}
	}
	return "public, max-age=604800"
}

func isAlreadyCompressedExt(urlPath string) bool {
	ext := strings.ToLower(path.Ext(urlPath))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico",
		".woff", ".woff2", ".mp3", ".ogg", ".wav",
		".mp4", ".webm", ".gz", ".br", ".zip", ".zst":
		return true
	default:
		return false
	}
}

func isAlreadyCompressedContentType(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
	if ct == "" {
		return false
	}
	if strings.HasPrefix(ct, "image/") || strings.HasPrefix(ct, "audio/") || strings.HasPrefix(ct, "video/") {
		return true
	}
	switch ct {
	case "application/octet-stream", "application/zip", "application/gzip", "application/x-gzip":
		return true
	default:
		return false
	}
}

func appendVaryAcceptEncoding(h http.Header) {
	for _, existing := range h.Values("Vary") {
		for _, part := range strings.Split(existing, ",") {
			if strings.EqualFold(strings.TrimSpace(part), "Accept-Encoding") {
				return
			}
		}
	}
	h.Add("Vary", "Accept-Encoding")
}

type gzipResponseWriter struct {
	http.ResponseWriter
	gz          *gzip.Writer
	wroteHeader bool
	bypass      bool
}

func (gw *gzipResponseWriter) WriteHeader(code int) {
	if gw.wroteHeader {
		return
	}
	gw.wroteHeader = true
	h := gw.ResponseWriter.Header()
	appendVaryAcceptEncoding(h)

	if code < 200 || code == http.StatusNoContent || code == http.StatusNotModified ||
		h.Get("Content-Encoding") != "" ||
		isAlreadyCompressedContentType(h.Get("Content-Type")) {
		gw.bypass = true
		gw.ResponseWriter.WriteHeader(code)
		return
	}

	h.Del("Content-Length")
	h.Set("Content-Encoding", "gzip")
	gz := gzipWriterPool.Get().(*gzip.Writer)
	gz.Reset(gw.ResponseWriter)
	gw.gz = gz
	gw.ResponseWriter.WriteHeader(code)
}

func (gw *gzipResponseWriter) Write(b []byte) (int, error) {
	if !gw.wroteHeader {
		if gw.ResponseWriter.Header().Get("Content-Type") == "" && len(b) > 0 {
			gw.ResponseWriter.Header().Set("Content-Type", http.DetectContentType(b))
		}
		gw.WriteHeader(http.StatusOK)
	}
	if gw.bypass || gw.gz == nil {
		return gw.ResponseWriter.Write(b)
	}
	return gw.gz.Write(b)
}

func (gw *gzipResponseWriter) Flush() {
	if gw.gz != nil {
		_ = gw.gz.Flush()
	}
	if f, ok := gw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (gw *gzipResponseWriter) close() {
	if gw.gz != nil {
		_ = gw.gz.Close()
		gw.gz.Reset(io.Discard)
		gzipWriterPool.Put(gw.gz)
		gw.gz = nil
	}
}

func withGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws" ||
			r.Header.Get("Upgrade") != "" ||
			r.Method == http.MethodHead ||
			r.Header.Get("Range") != "" ||
			!strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") ||
			isAlreadyCompressedExt(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		gw := &gzipResponseWriter{ResponseWriter: w}
		defer gw.close()
		next.ServeHTTP(gw, r)
	})
}
