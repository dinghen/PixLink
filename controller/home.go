package controller

import (
	"fmt"
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
)

type data struct {
	Bannes []string `json:"banners"`
	Image1 []string `json:"images1"`
	Image2 []string `json:"images2"`
}

func Hanledata(c *gin.Context) {
	banne, _ := pickWithoutReplacement(banners, 3)
	pick, _ := pickWithoutReplacement(images, 10)
	resp := data{
		Bannes: banne,
		Image1: pick[:5],
		Image2: pick[5:10],
	}

	c.JSON(http.StatusOK, resp)
}

func pickWithoutReplacement(pool []string, n int) ([]string, error) {
	if n <= 0 || n > len(pool) {
		return nil, fmt.Errorf("invalid sample count: %d (pool size: %d)", n, len(pool))
	}

	cp := make([]string, len(pool))
	copy(cp, pool)
	rand.Shuffle(len(cp), func(i, j int) {
		cp[i], cp[j] = cp[j], cp[i]
	})
	return cp[:n], nil
}
