package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		code   int
		want   response
		allow  string
	}{
		{"root", "GET", "/", 200, response{Service: "ai-test-data", Message: "Hello from cloud development"}, ""},
		{"health", "GET", "/healthz", 200, response{Status: "ok"}, ""},
		{"ready", "GET", "/readyz", 200, response{Status: "ok"}, ""},
		{"missing", "GET", "/missing", 404, response{Error: "not found"}, ""},
		{"wrong method", "POST", "/healthz", 405, response{Error: "method not allowed"}, "GET, HEAD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			newHandler().ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
			if w.Code != tt.code {
				t.Fatalf("status = %d; want %d", w.Code, tt.code)
			}
			if got := w.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Errorf("Content-Type = %q", got)
			}
			if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("X-Content-Type-Options = %q", got)
			}
			if got := w.Header().Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q; want %q", got, tt.allow)
			}
			var got response
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("body = %+v; want %+v", got, tt.want)
			}
		})
	}
}

func TestListenAddress(t *testing.T) {
	t.Setenv("LISTEN_ADDR", "")
	if got := listenAddress(); got != ":8080" {
		t.Fatalf("default address = %q", got)
	}
	t.Setenv("LISTEN_ADDR", "127.0.0.1:9999")
	if got := listenAddress(); got != "127.0.0.1:9999" {
		t.Fatalf("configured address = %q", got)
	}
}

func TestHead(t *testing.T) {
	server := httptest.NewServer(newHandler())
	defer server.Close()
	resp, err := server.Client().Head(server.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var buf [1]byte
	if n, _ := resp.Body.Read(buf[:]); n != 0 {
		t.Fatal("HEAD returned a response body")
	}
}
