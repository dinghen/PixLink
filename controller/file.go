package controller

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"path"

	"github.com/dinghen/PixLink/pkg/storage"
	"github.com/dinghen/PixLink/pkg/utils"
	"github.com/gin-gonic/gin"
)

func NewUploadHandler(sf storage.StorageFactory, shorten func(string, int64, bool) (string, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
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

		sum := utils.MD5(data)
		key := hex.EncodeToString(sum)
		filename := key + path.Ext(fileheader.Filename)
		userId := c.GetInt64("User.ID")
		var filePath string
		if userId == 0 {
			filePath = "/public/" + filename
		} else {
			filePath = fmt.Sprintf("/%d/%s", userId, filename)
		}

		varUrl, err := sf.CreateStorage().Upload(bytes.NewReader(data), sum, filePath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{})
			return
		}

		shortUrl, err := shorten(varUrl, userId, userId == 0)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{})
			return
		}

		c.JSON(http.StatusOK, gin.H{"url": shortUrl})

	}
}
