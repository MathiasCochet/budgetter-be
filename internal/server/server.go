// Package server wires the HTTP routes of the Budgetter API.
package server

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	budgetpb "github.com/MathiasCochet/budgetter-be/gen/budget/v1"
)

// ContentTypeProtobuf is the media type of every request and response body.
const ContentTypeProtobuf = "application/x-protobuf"

// Pinger reports whether the database is reachable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// New returns the API handler. Every route requires the bearer token.
func New(db Pinger, token string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(db))
	return requireToken(token, mux)
}

func requireToken(token string, next http.Handler) http.Handler {
	want := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || subtle.ConstantTimeCompare([]byte(got), want) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func health(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		resp := &budgetpb.HealthResponse{Status: "ok", DatabaseOk: true}
		code := http.StatusOK
		if err := db.Ping(ctx); err != nil {
			slog.Warn("health: database ping failed", "err", err)
			resp.Status = "degraded"
			resp.DatabaseOk = false
			code = http.StatusServiceUnavailable
		}
		writeProto(w, code, resp)
	}
}

func writeProto(w http.ResponseWriter, code int, m proto.Message) {
	body, err := proto.Marshal(m)
	if err != nil {
		slog.Error("marshal response", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", ContentTypeProtobuf)
	w.WriteHeader(code)
	// A write error means the client went away. There is nothing left to send.
	_, _ = w.Write(body)
}
