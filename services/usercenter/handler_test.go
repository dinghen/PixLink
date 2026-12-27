package usercenter

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/dinghen/PixLink/pkg/log"
	"github.com/gin-gonic/gin"
)

type memoryStore struct {
	mu    sync.Mutex
	users map[string]*Account
	next  int64
}

func newMemoryStore() *memoryStore {
	return &memoryStore{users: make(map[string]*Account), next: 1}
}

func (m *memoryStore) GetByUsername(_ context.Context, username string) (*Account, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	account, ok := m.users[username]
	if !ok {
		return nil, nil
	}
	copy := *account
	return &copy, nil
}

func (m *memoryStore) CreateUser(_ context.Context, username, passwordHash, name string, _ int64) (*Account, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.users[username]; ok {
		return nil, ErrUsernameTaken
	}
	account := &Account{ID: m.next, Name: name, PasswordHash: passwordHash}
	m.next++
	m.users[username] = account
	copy := *account
	return &copy, nil
}

func newHandlerEngine(store Store) *gin.Engine {
	gin.SetMode(gin.TestMode)
	logger := log.NewLogger()
	logger.SetOutput(io.Discard)
	handler := NewHandler(store, []byte("test-key"), logger)
	engine := gin.New()
	handler.RegisterRoutes(engine.Group("/api"))
	return engine
}

func TestPasswordLoginAndCheckAuth(t *testing.T) {
	engine := newHandlerEngine(newMemoryStore())
	body := []byte(`{"username":"alice","password":"password123"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/login/password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	var token string
	for _, cookie := range cookies {
		if cookie.Name == CookieName {
			token = cookie.Value
		}
	}
	if token == "" {
		t.Fatal("missing session cookie")
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/login/check/auth?access_token="+token, nil)
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("check status = %d", rec.Code)
	}
	var user struct {
		ID        int64  `json:"id"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	if user.ID != 1 || user.Name != "alice" {
		t.Fatalf("user = %+v", user)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/login/password", bytes.NewReader([]byte(`{"username":"alice","password":"wrong-password"}`)))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/login/check/auth?access_token=bad", nil)
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad token status = %d", rec.Code)
	}
}

func TestPasswordLoginValidation(t *testing.T) {
	engine := newHandlerEngine(newMemoryStore())
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{"invalid json", `{`, http.StatusBadRequest},
		{"short username", `{"username":"ab","password":"password123"}`, http.StatusBadRequest},
		{"bad username", `{"username":"bad name","password":"password123"}`, http.StatusBadRequest},
		{"short password", `{"username":"alice","password":"short"}`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/login/password", bytes.NewReader([]byte(tc.body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestSessionCookieSecureBehindTLSProxy(t *testing.T) {
	engine := newHandlerEngine(newMemoryStore())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/login/password", bytes.NewReader([]byte(`{"username":"alice","password":"password123"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	found := false
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == CookieName {
			found = true
			if !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != int(TokenTTL.Seconds()) || cookie.Path != "/" {
				t.Fatalf("cookie attributes = %+v", cookie)
			}
		}
	}
	if !found {
		t.Fatal("missing cookie")
	}
}
