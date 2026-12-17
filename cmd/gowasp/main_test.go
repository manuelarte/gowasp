package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"

	"github.com/manuelarte/gowasp"
)

func TestWebHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Header("X-Test-Middleware", "applied")
		c.Next()
	})
	dist := fstest.MapFS{
		"web/dist/index.html":    {Data: []byte("<html>frontend</html>")},
		"web/dist/assets/app.js": {Data: []byte("app")},
		"web/dist/assets/noext":  {Data: []byte("asset")},
		"web/dist/favicon.ico":   {Data: []byte("icon")},
	}
	if err := registerWebHandlers(router, dist); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		method, path, body, contentType string
		status                          int
	}{
		{http.MethodGet, "/web/", "<html>frontend</html>", "text/html", http.StatusOK},
		{http.MethodGet, "/web/posts/5", "<html>frontend</html>", "text/html", http.StatusOK},
		{http.MethodGet, "/web/login", "<html>frontend</html>", "text/html", http.StatusOK},
		{http.MethodHead, "/web/posts/5", "", "text/html", http.StatusOK},
		{http.MethodGet, "/web/assets/app.js", "app", "", http.StatusOK},
		{http.MethodGet, "/web/assets/noext", "asset", "", http.StatusOK},
		{http.MethodGet, "/web/favicon.ico", "icon", "", http.StatusOK},
		{http.MethodGet, "/web/assets/missing", "", "", http.StatusNotFound},
		{http.MethodGet, "/web/assets/missing.js", "", "", http.StatusNotFound},
		{http.MethodGet, "/web/missing.png", "", "", http.StatusNotFound},
		{http.MethodPost, "/web/posts/5", "", "", http.StatusNotFound},
		{http.MethodGet, "/posts/5", "", "", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.status, rec.Body.String())
			}
			if tt.status == http.StatusOK && rec.Body.String() != tt.body {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.body)
			}
			if tt.contentType != "" && !strings.HasPrefix(rec.Header().Get("Content-Type"), tt.contentType) {
				t.Errorf("Content-Type = %q, want prefix %q", rec.Header().Get("Content-Type"), tt.contentType)
			}
			if rec.Header().Get("X-Test-Middleware") != "applied" {
				t.Error("Gin middleware was not applied")
			}
		})
	}
}

func TestWebHandlersMissingIndex(t *testing.T) {
	router := gin.New()
	if err := registerWebHandlers(router, fstest.MapFS{}); err == nil {
		t.Fatal("expected an error for a missing web index")
	}
	if len(router.Routes()) != 0 {
		t.Error("routes were registered despite missing web index")
	}
}

func TestSwaggerHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Header("X-Test-Middleware", "applied")
		c.Next()
	})
	if err := registerSwaggerHandlers(router, gowasp.OpenAPI); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		path        string
		status      int
		contains    string
		contentType string
		location    string
	}{
		{"/swagger", http.StatusMovedPermanently, "", "", "/swagger/"},
		{"/swagger/", http.StatusOK, "swagger-ui", "text/html", ""},
		{"/swagger/index.html", http.StatusMovedPermanently, "", "", "./"},
		{"/swagger/swagger-initializer.js", http.StatusOK, `url: "/docs"`, "application/javascript", ""},
		{"/swagger/swagger-ui.css", http.StatusOK, "swagger-ui", "text/css", ""},
		{"/swagger/missing.js", http.StatusNotFound, "", "", ""},
		{"/docs", http.StatusOK, "", "", ""},
		{"/unrelated", http.StatusNotFound, "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.status, rec.Body.String())
			}
			if rec.Header().Get("X-Test-Middleware") != "applied" && tt.path != "/swagger" {
				t.Error("Gin middleware was not applied")
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body does not contain %q", tt.contains)
			}
			if tt.contentType != "" && !strings.HasPrefix(rec.Header().Get("Content-Type"), tt.contentType) {
				t.Errorf("Content-Type = %q, want prefix %q", rec.Header().Get("Content-Type"), tt.contentType)
			}
			if tt.location != "" && rec.Header().Get("Location") != tt.location {
				t.Errorf("Location = %q, want %q", rec.Header().Get("Location"), tt.location)
			}
			if tt.path == "/docs" && !bytes.Equal(rec.Body.Bytes(), gowasp.OpenAPI) {
				t.Error("response does not match the embedded OpenAPI specification")
			}
		})
	}
}

func TestSwaggerHandlersInvalidConfig(t *testing.T) {
	router := gin.New()
	if err := registerSwaggerHandlers(router, nil); err == nil {
		t.Fatal("expected an error for an empty OpenAPI specification")
	}
	if len(router.Routes()) != 0 {
		t.Error("routes were registered despite invalid configuration")
	}
}
