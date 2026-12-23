package shorturl

import (
	"context"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/dinghen/PixLink/pkg/config"
	proto "github.com/dinghen/PixLink/services/shorturl/proto"
)

var (
	conn *grpc.ClientConn
	once sync.Once
)

// NewShortUrlClientPool 返回共享连接；第一次调用按配置地址建立，之后复用同一条。
func NewShortUrlClientPool() *grpc.ClientConn {
	once.Do(func() {
		addr := config.GetConfig().DependOn.ShortUrl.Address
		conn, _ = grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	})
	return conn
}

func Shorten(originalUrl string, userID int64, isPublic bool) (string, error) {
	resp, err := proto.NewShortUrlClient(NewShortUrlClientPool()).GetShortUrl(
		context.Background(),
		&proto.Url{Url: originalUrl, UserID: userID, IsPublic: isPublic},
	)
	if err != nil {
		return "", err
	}
	return resp.Url, nil
}
