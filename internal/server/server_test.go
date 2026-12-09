package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	budgetpb "github.com/MathiasCochet/budgetter-be/gen/budget/v1"
)

const testToken = "test-token"

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

// getHealth sends GET /health with the given Authorization header ("" omits it).
func getHealth(t *testing.T, h http.Handler, auth string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

func TestHealth(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantStatus int
		want       *budgetpb.HealthResponse
	}{
		{
			name:       "database up",
			wantStatus: http.StatusOK,
			want:       &budgetpb.HealthResponse{Status: "ok", DatabaseOk: true},
		},
		{
			name:       "database down",
			pingErr:    errors.New("connection refused"),
			wantStatus: http.StatusServiceUnavailable,
			want:       &budgetpb.HealthResponse{Status: "degraded", DatabaseOk: false},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp := getHealth(t, New(fakeDB{err: tc.pingErr}, testToken), "Bearer "+testToken)

			if got := resp.StatusCode; got != tc.wantStatus {
				t.Errorf("GET /health status = %d, want %d", got, tc.wantStatus)
			}
			if got := resp.Header.Get("Content-Type"); got != ContentTypeProtobuf {
				t.Errorf("GET /health Content-Type = %q, want %q", got, ContentTypeProtobuf)
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			got := &budgetpb.HealthResponse{}
			if err := proto.Unmarshal(body, got); err != nil {
				t.Fatalf("proto.Unmarshal(body) = %v, want nil", err)
			}
			if diff := cmp.Diff(tc.want, got, protocmp.Transform()); diff != "" {
				t.Errorf("GET /health body mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRejectsBadToken(t *testing.T) {
	tests := []struct {
		name string
		auth string
	}{
		{name: "missing", auth: ""},
		{name: "wrong token", auth: "Bearer nope"},
		{name: "wrong scheme", auth: "Basic " + testToken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp := getHealth(t, New(fakeDB{}, testToken), tc.auth)
			if got, want := resp.StatusCode, http.StatusUnauthorized; got != want {
				t.Errorf("GET /health with Authorization %q status = %d, want %d", tc.auth, got, want)
			}
		})
	}
}
