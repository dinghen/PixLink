package usercenter

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/dinghen/PixLink/pkg/log"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const requestTimeout = 3 * time.Second

type Handler struct {
	store  Store
	jwtKey []byte
	log    log.ILogger
}

func NewHandler(store Store, jwtKey []byte, logger log.ILogger) *Handler {
	if logger == nil {
		logger = log.NewLogger()
	}
	return &Handler{store: store, jwtKey: jwtKey, log: logger}
}

func (h *Handler) RegisterRoutes(api *gin.RouterGroup) {
	group := api.Group("/v1/login")
	group.POST("/password", h.PasswordLogin)
	group.GET("/check/auth", h.CheckAuth)
}

type passwordLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// PasswordLogin signs in an existing local account. The first login for a
// valid username creates that account.
func (h *Handler) PasswordLogin(c *gin.Context) {
	var req passwordLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}
	username := strings.TrimSpace(req.Username)
	if !validUsername(username) || !validPassword(req.Password) {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), requestTimeout)
	defer cancel()

	account, err := h.store.GetByUsername(ctx, username)
	if err != nil {
		h.log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}
	if account == nil {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			h.log.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{})
			return
		}
		account, err = h.store.CreateUser(ctx, username, string(hash), username, time.Now().Unix())
		if errors.Is(err, ErrUsernameTaken) {
			account, err = h.store.GetByUsername(ctx, username)
		}
		if err != nil || account == nil {
			h.log.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{})
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(req.Password)) != nil {
			c.JSON(http.StatusUnauthorized, gin.H{})
			return
		}
	} else if account.PasswordHash == "" || bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}

	token, err := SignToken(h.jwtKey, account.ID, account.Name, account.AvatarURL, time.Now())
	if err != nil {
		h.log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}
	setSessionCookie(c, token)
	c.JSON(http.StatusOK, gin.H{"redirect_url": "/"})
}

func (h *Handler) CheckAuth(c *gin.Context) {
	raw := c.Query("access_token")
	if raw == "" {
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}
	claims, err := VerifyToken(h.jwtKey, raw)
	if err != nil {
		h.log.WarnF("invalid access token: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":         claims.UserID,
		"name":       claims.Name,
		"avatar_url": claims.Avatar,
	})
}

func setSessionCookie(c *gin.Context, token string) {
	secure := c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(TokenTTL),
		MaxAge:   int(TokenTTL.Seconds()),
		HttpOnly: false, // existing menu reads the payload client-side
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func validUsername(username string) bool {
	if len(username) < 3 || len(username) > 32 {
		return false
	}
	for _, r := range username {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-', r == '.':
		default:
			return false
		}
	}
	return true
}

func validPassword(password string) bool {
	return len(password) >= 8 && len(password) <= 72
}
