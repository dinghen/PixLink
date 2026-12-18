package router

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStudyRoutingEdges(t *testing.T) {
	t.Chdir(t.TempDir())
	r := gin.Default()
	Setup(r)
	for _, tc := range []struct {
		method, path string
		code         int
		location     string
	}{
		{"POST", "/health", 404, ""}, {"GET", "/api/v1/file/upload", 404, ""},
		{"GET", "/healthy", 404, ""}, {"GET", "/ping", 404, ""}, {"GET", "/api/missing", 404, ""},
		{"GET", "/api/v1/home/", 301, "/api/v1/home"}, {"POST", "/api/v1/file/upload/", 307, "/api/v1/file/upload"},
		{"OPTIONS", "/api/missing", 204, ""},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.code || w.Header().Get("Location") != tc.location {
			t.Errorf("%s %s: got %d %q, want %d %q", tc.method, tc.path, w.Code, w.Header().Get("Location"), tc.code, tc.location)
		}
	}
}
