package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestServeServesFile(t *testing.T) {
	dir := t.TempDir()
	content := []byte("hello static")
	os.WriteFile(filepath.Join(dir, "index.txt"), content, 0644)

	fs := http.FileServer(http.Dir(dir))
	srv := httptest.NewServer(loggingMiddleware(fs))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/index.txt")
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != string(content) {
		t.Fatalf("返回内容不符: %q", string(body))
	}
}

func TestMiddlewarePassesThrough(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(201)
	})
	h := loggingMiddleware(next)
	req := httptest.NewRequest("GET", "/x", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("中间件应透传状态码, got %d", rec.Code)
	}
}
