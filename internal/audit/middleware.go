package audit

import (
	"net"
	"net/http"
)

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rc := RequestContext{
			IP:        clientIP(r),
			UserAgent: r.UserAgent(),
			URL:       r.URL.Path,
		}
		next.ServeHTTP(w, r.WithContext(WithRequest(r.Context(), rc)))
	})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
