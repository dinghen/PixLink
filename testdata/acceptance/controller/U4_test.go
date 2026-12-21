package controller

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc64"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dinghen/PixLink/pkg/storage/cos"
	"github.com/gin-gonic/gin"
)

func TestStudyStoreChain(t *testing.T) {
	for _, status := range []int{200, 403} {
		var puts atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "PUT" {
				t.Error("expected PUT")
			}
			puts.Add(1)
			checksum := crc64.New(crc64.MakeTable(crc64.ECMA))
			if _, err := io.Copy(checksum, r.Body); err != nil {
				t.Error(err)
			}
			w.Header().Set("x-cos-hash-crc64ecma", fmt.Sprint(checksum.Sum64()))
			w.WriteHeader(status)
		}))
		defer server.Close()
		calls := 0
		sf := cos.NewCosStorageFactory(server.URL, "local", "placeholder", "https://cdn.invalid")
		upload := studyUpload(sf, func(url string, id int64, public bool) (string, error) {
			calls++
			if puts.Load() != 1 || !strings.HasPrefix(url, "https://cdn.invalid/") || !public || id != 0 {
				return "", errors.New("order, prefix or identity")
			}
			return "short", nil
		})
		r := gin.New()
		r.POST("/", upload)
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		p, err := form.CreateFormFile("file", "small.png")
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(p, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
			t.Fatal(err)
		}
		if err = form.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/", &buf)
		req.Header.Set("Content-Type", form.FormDataContentType())
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if puts.Load() == 0 || (status == 200 && (w.Code != 200 || w.Body.String() != "{\"url\":\"short\"}" || calls != 1)) || (status == 403 && (w.Code != 500 || w.Body.String() != "{}" || calls != 0)) {
			t.Errorf("upstream %d: status %d body %q calls=%d", status, w.Code, w.Body.String(), calls)
		}
	}
}
