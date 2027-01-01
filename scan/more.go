// Package scan tries which form of a log line GitHub's code scan accepts. It is never merged.
package scan

import (
	"log/slog"
	"net/http"
	"strings"
)

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"

// requestID is s written anew from the letters an id may have, or nothing.
func requestID(s string) string {
	if len(s) > 64 {
		return ""
	}
	out := make([]byte, 0, len(s))
	for i := range len(s) {
		at := strings.IndexByte(letters, s[i])
		if at < 0 {
			return ""
		}
		out = append(out, letters[at])
	}
	return string(out)
}

// D01IDRebuilt logs the id written anew.
func D01IDRebuilt(_ http.ResponseWriter, r *http.Request) {
	if vs := values(r.Header, "X-Request-Id"); len(vs) > 0 {
		if id := requestID(vs[0]); id != "" {
			slog.Info("d01", "id", id)
		}
	}
}

// D02PathFunc cleans behind a transform of the app.
func D02PathFunc(f func(*http.Request) string) http.HandlerFunc {
	return func(_ http.ResponseWriter, r *http.Request) {
		p := r.URL.EscapedPath()
		if f != nil {
			p = f(r)
		}
		args := []any{"method", r.Method, "path", oneLine(p)}
		slog.Default().Log(r.Context(), slog.LevelInfo, "d02", args...)
	}
}

// D03PathEscaped logs the path as it was sent, in which a line break is %0A.
func D03PathEscaped(_ http.ResponseWriter, r *http.Request) {
	slog.Info("d03", "path", r.URL.EscapedPath())
}
