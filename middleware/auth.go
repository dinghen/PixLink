package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/log"
	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return AuthWithConfig(config.GetConfig(), nil)
}

func AuthWithConfig(cfg *config.Config, client *http.Client) gin.HandlerFunc {
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token := strings.TrimPrefix(header, "Bearer ")

		// Anonymous request: no Bearer token. Let it through without calling the user center.
		if token == "" {
			c.Next()
			return
		}
		if token == header {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		if cfg == nil || strings.TrimSpace(cfg.DependOn.User.Address) == "" {
			if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
				c.Next()
				return
			}
			c.AbortWithStatus(http.StatusServiceUnavailable)
			return
		}

		baseUrl := strings.TrimRight(cfg.DependOn.User.Address, "/")
		reqUrl := baseUrl + "/api/v1/login/check/auth?access_token=" + url.QueryEscape(token)
		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, reqUrl, nil)
		if err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			// The user center is optional identity enrichment. Reads degrade to anonymous on transport errors.
			log.WarnF("user center unavailable: %v", err)
			if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
				c.Next()
				return
			}
			c.AbortWithStatus(http.StatusServiceUnavailable)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusUnauthorized {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		if resp.StatusCode != http.StatusOK {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		var info struct {
			ID        int64  `json:"id"`
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		}

		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&info); err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		c.Set("User.ID", info.ID)
		c.Set("User.Name", info.Name)
		c.Set("User.AvatarUrl", info.AvatarURL)

		c.Next()
	}
}
