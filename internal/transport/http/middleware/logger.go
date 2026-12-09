package middleware

import (
	"net/http"
	"strconv"
	"strings"

	logger "github.com/clhupep/simple-logger"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func buildRequestMessage(r *http.Request, status int, bytesWritten int) string {
	var result strings.Builder
	result.WriteString(r.RemoteAddr)
	result.WriteString("-")
	result.WriteString(r.Method)
	result.WriteString("-")
	result.WriteString(strconv.Itoa(status))
	result.WriteString("-")
	result.WriteString(strconv.Itoa(bytesWritten))
	return result.String()
}

func Logger(l *logger.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			l.Info(buildRequestMessage(r, ww.Status(), ww.BytesWritten()))
		})
	}
}
