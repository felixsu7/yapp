package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Middleware is a function that takes a CustomHandlerFunc and returns a new CustomHandlerFunc with added/modified functionality.
type Middleware func(http.HandlerFunc) http.HandlerFunc

// UseMiddleware chains middlewares which process the request before passing it to the original
// The first passed middleware will process the request first, not the last one.
func UseMiddleware(original http.HandlerFunc, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		original = middlewares[i](original)
	}

	return original
}

func Logger(next http.HandlerFunc) http.HandlerFunc {
	reqIDCounter := atomic.Uint64{}
	return func(w http.ResponseWriter, r *http.Request) {
		before := time.Now()
		var reqHeaders strings.Builder
		for name, headers := range r.Header {
			reqHeaders.WriteString(fmt.Sprintf("[%s: %s] ", name, strings.Join(headers, ", ")))
		}

		reqID := reqIDCounter.Add(1)

		slog.Debug("REQUEST", "requestID", reqID, "method", r.Method, "uri", r.RequestURI, "client_addr", r.RemoteAddr, "request_headers", strings.TrimSpace(reqHeaders.String()))

		lw := &logWriter{ //nolint:varnamelen
			ResponseWriter: w,
			code:           http.StatusOK,
			header:         w.Header(),
			body:           make([]byte, 0),
		}

		next(lw, r)

		var resHeaders strings.Builder
		for name, headers := range lw.header {
			resHeaders.WriteString(fmt.Sprintf("[%s: %q] ", name, strings.Join(headers, ", ")))
		}

		slog.Debug("RESPONSE", "requestID", reqID, "status", strconv.FormatInt(int64(lw.code), 10)+" "+http.StatusText(lw.code), "response_headers", strings.TrimSpace(resHeaders.String()), "elapsed", time.Since(before).String())
	}
}

type logWriter struct {
	http.ResponseWriter
	code   int
	header http.Header
	body   []byte
}

func (lw *logWriter) Write(body []byte) (int, error) {
	lw.body = append(lw.body, body...)

	return lw.ResponseWriter.Write(body)
}

func (lw *logWriter) Header() http.Header {
	return lw.header
}

func (lw *logWriter) WriteHeader(code int) {
	lw.code = code
	lw.ResponseWriter.WriteHeader(code)
}

// Unwrap supports http.ResponseController.
func (lw *logWriter) Unwrap() http.ResponseWriter { return lw.ResponseWriter }
