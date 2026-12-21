package middleware

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/dinghen/PixLink/pkg/config"
	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token := strings.TrimPrefix(header, "Bearer ")

		if c.Request.URL.Path == "/health" && token == "" {
			c.Next()
			return
		}

		if token == header || token == "" || header == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		baseUrl := strings.TrimRight(config.GetConfig().DependOn.User.Address, "/")
		reqUrl := baseUrl + "/api/v1/login/check/auth?access_token=" + url.QueryEscape(token)

		resp, err := http.Get(reqUrl)
		if err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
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

		if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		c.Set("User.ID", info.ID)
		c.Set("User.Name", info.Name)
		c.Set("User.AvatarUrl", info.AvatarURL)

		c.Next()
	}
}
