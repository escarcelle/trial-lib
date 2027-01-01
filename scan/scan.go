// Package scan tries which form of a log line GitHub's code scan accepts. It is never merged.
package scan

import (
	"log/slog"
	"net/http"
	"regexp"
	"strings"
)

var idForm = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func valid(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// values reads every spelling of a field, as the library does.
func values(h http.Header, name string) (out []string) {
	for k, vs := range h {
		if strings.EqualFold(k, name) {
			out = append(out, vs...)
		}
	}
	return out
}

func oneLine(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\n", " "), "\r", " ")
}

// A01PathRaw is today's form.
func A01PathRaw(_ http.ResponseWriter, r *http.Request) { slog.Info("a01", "path", r.URL.Path) }

// A02PathCleaned takes line breaks out.
func A02PathCleaned(_ http.ResponseWriter, r *http.Request) {
	slog.Info("a02", "path", oneLine(r.URL.Path))
}

// A03MethodRaw logs the method.
func A03MethodRaw(_ http.ResponseWriter, r *http.Request) { slog.Info("a03", "method", r.Method) }

// A04MethodCleaned cleans it.
func A04MethodCleaned(_ http.ResponseWriter, r *http.Request) {
	slog.Info("a04", "method", oneLine(r.Method))
}

// B01IDLoop is today's form: every header is walked, a loop checks the value.
func B01IDLoop(_ http.ResponseWriter, r *http.Request) {
	if vs := values(r.Header, "X-Request-Id"); len(vs) > 0 && valid(vs[0]) {
		slog.Info("b01", "id", vs[0])
	}
}

// B02IDPattern checks with a pattern in place.
func B02IDPattern(_ http.ResponseWriter, r *http.Request) {
	if vs := values(r.Header, "X-Request-Id"); len(vs) > 0 && idForm.MatchString(vs[0]) {
		slog.Info("b02", "id", vs[0])
	}
}

// B03IDCleaned cleans after the loop.
func B03IDCleaned(_ http.ResponseWriter, r *http.Request) {
	if vs := values(r.Header, "X-Request-Id"); len(vs) > 0 && valid(vs[0]) {
		slog.Info("b03", "id", oneLine(vs[0]))
	}
}

// B04IDDirect reads the one field alone and cleans it.
func B04IDDirect(_ http.ResponseWriter, r *http.Request) {
	if vs := r.Header.Values("X-Request-Id"); len(vs) > 0 && valid(vs[0]) {
		slog.Info("b04", "id", oneLine(vs[0]))
	}
}
