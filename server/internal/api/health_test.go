package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeDB struct{ err error }

func (d *fakeDB) Ping(context.Context) error { return d.err }

func TestHealthAndReadiness(t *testing.T) {
	db := &fakeDB{}
	h := Handler(db)
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/healthz", http.StatusOK},
		{"/readyz", http.StatusOK},
	} {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if r.Code != tc.want {
			t.Fatalf("%s: got %d, want %d", tc.path, r.Code, tc.want)
		}
	}
	db.err = errors.New("database disconnected")
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/healthz", http.StatusOK},
		{"/readyz", http.StatusServiceUnavailable},
	} {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if r.Code != tc.want {
			t.Fatalf("%s: got %d, want %d", tc.path, r.Code, tc.want)
		}
	}
	db.err = nil
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if r.Code != http.StatusOK {
		t.Fatalf("recovered readiness: got %d", r.Code)
	}
}
