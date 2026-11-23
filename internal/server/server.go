// Package server assembles the HTTP surface: REST, MCP Streamable HTTP,
// a health check, bearer-token authentication and cross-origin
// protection. It holds no domain logic.
package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Options struct {
	// Token is the required bearer token; empty disables authentication.
	Token string
	REST  http.Handler
	MCP   *mcp.Server
}

// Handler routes:
//
//	GET /healthz  no auth, for container health checks
//	/mcp          MCP Streamable HTTP (stateless, JSON responses)
//	/             REST API
func Handler(opts Options) http.Handler {
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return opts.MCP
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})

	cop := http.NewCrossOriginProtection()
	auth := bearer(opts.Token)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("ok\n"))
	})
	mux.Handle("/mcp", auth(cop.Handler(mcpHandler)))
	mux.Handle("/", auth(cop.Handler(opts.REST)))
	return mux
}

// bearer returns middleware that requires "Authorization: Bearer <token>".
func bearer(token string) func(http.Handler) http.Handler {
	if token == "" {
		return func(next http.Handler) http.Handler { return next }
	}
	// Compare digests so the comparison is constant-time regardless of length.
	want := sha256.Sum256([]byte(token))
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			sum := sha256.Sum256([]byte(got))
			if !ok || subtle.ConstantTimeCompare(sum[:], want[:]) != 1 {
				w.Header().Set("WWW-Authenticate", `Bearer realm="agentbackpack"`)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":{"kind":"unauthorized","message":"missing or invalid bearer token"}}` + "\n"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
