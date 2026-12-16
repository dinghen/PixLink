package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStudyOrder(t *testing.T) {
	for _, method := range []string{"GET", "OPTIONS"} {
		visited, handled := 0, 0
		r := gin.New()
		r.Use(Cors(), func(c *gin.Context) { visited++; c.Next() })
		r.Any("/gate", func(c *gin.Context) { handled++ })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, "/gate", nil))
		if method == "GET" && (visited != 1 || handled != 1 || w.Code != 200) {
			t.Errorf("GET %d %d %d", visited, handled, w.Code)
		}
		if method == "OPTIONS" && (visited != 0 || handled != 0 || w.Code != 204) {
			t.Errorf("OPTIONS %d %d %d", visited, handled, w.Code)
		}
	}
}
