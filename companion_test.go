//go:build !js

package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLocalOnly(t *testing.T) {
	h := localHandler(nil, "test")
	for _, tc := range []struct {
		method, path, host, source, key string
		want                            int
	}{
		{"GET", "/", host, "", "", 200}, {"GET", "/", "other.example", "", "", 403},
		{"GET", "/app.js", host, "", "", 200}, {"POST", "/self", host, "https://other.example", "test", 403},
		{"POST", "/self", host, origin, "wrong", 403}, {"POST", "/self", host, "", "test", 403},
		{"POST", "/status", host, origin, "test", 404}, {"GET", "/linked.db", host, "", "", 404},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Host = tc.host
		r.Header.Set("Origin", tc.source)
		r.Header.Set("X-Studio", tc.key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want || strings.Contains(w.Body.String(), "%!") {
			t.Errorf("%s %s: %d", tc.method, tc.path, w.Code)
		}
	}
}
