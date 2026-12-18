package controller

import (
	"bytes"
	"io"
	"net/http"

	"github.com/dinghen/PixLink/pkg/utils"
	"github.com/gin-gonic/gin"
)

func Uplaod(c *gin.Context) {
	fileheader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}
	file, err := fileheader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	if !utils.IsImage(bytes.NewReader(data)) {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	//sum := utils.MD5(data)
	//key := hex.EncodeToString(sum)

	c.JSON(http.StatusOK,gin.H{})
}
