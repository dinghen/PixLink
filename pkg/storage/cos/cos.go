package cos

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/dinghen/PixLink/pkg/storage"
	cos "github.com/tencentyun/cos-go-sdk-v5"
)

type CosStorageFactory struct {
	bucketURL string
	secretID  string
	secretKey string
	cdn       string
}

func NewCosStorageFactory(bucketUrl, secretID, secretKey, cdn string) storage.StorageFactory {
	return &CosStorageFactory{
		bucketURL: strings.TrimRight(bucketUrl, "/"),
		secretID:  secretID,
		secretKey: secretKey,
		cdn:       strings.TrimRight(cdn, "/"),
	}
}

type CosStorage struct {
	client    *cos.Client
	bucketURL string
	cdn       string
}

func (f *CosStorageFactory) CreateStorage() storage.Storage {
	u, _ := url.Parse(f.bucketURL)
	client := cos.NewClient(&cos.BaseURL{BucketURL: u}, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  f.secretID,
			SecretKey: f.secretKey,
		},
	})
	return &CosStorage{
		client:    client,
		bucketURL: f.bucketURL,
		cdn:       f.cdn,
	}
}

func (s *CosStorage) Upload(r io.Reader, md5Sum []byte, key string) (string, error) {
	data, err := io.ReadAll(r)

	if err != nil {
		return "", err
	}

	digest := md5Sum

	if len(digest) == 0 {
		sum := md5.Sum(data)
		digest = sum[:]
	}

	opt := &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: "image/png",
			ContentMD5:  base64.StdEncoding.EncodeToString(digest),
		},
	}

	if _, err := s.client.Object.Put(context.Background(), key, bytes.NewReader(data), opt); err != nil {
		return "", err
	}

	prefix := s.cdn
	if prefix == "" {
		prefix = s.bucketURL
	}
	if !strings.HasPrefix(key, "/") {
		key = "/" + key
	}
	return prefix + key, nil
}
