package shorturl

import (
	"context"
	"fmt"
	"time"

	"github.com/dinghen/PixLink/services"
	"github.com/dinghen/PixLink/services/shorturl/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const defaultRPCTimeout = 3 * time.Second

type Client struct {
	conn   *grpc.ClientConn
	client proto.ShortUrlClient
}

func NewClient(address, accessToken string) (*Client, error) {
	if address == "" {
		return nil, fmt.Errorf("short-url address is empty")
	}
	if accessToken == "" {
		return nil, fmt.Errorf("short-url access token is empty")
	}
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(authUnaryClientInterceptor(accessToken)),
	)
	if err != nil {
		return nil, fmt.Errorf("create short-url gRPC connection: %w", err)
	}
	return &Client{conn: conn, client: proto.NewShortUrlClient(conn)}, nil
}

func authUnaryClientInterceptor(accessToken string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx = services.AppendBearerTokenToContext(ctx, accessToken)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func (c *Client) Shorten(ctx context.Context, originalURL string, userID int64, isPublic bool) (string, error) {
	if c == nil || c.client == nil {
		return "", fmt.Errorf("short-url client is not initialized")
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultRPCTimeout)
		defer cancel()
	}
	resp, err := c.client.GetShortUrl(ctx, &proto.Url{Url: originalURL, UserID: userID, IsPublic: isPublic})
	if err != nil {
		return "", fmt.Errorf("get short URL: %w", err)
	}
	if resp == nil || resp.Url == "" {
		return "", fmt.Errorf("short-url service returned an empty URL")
	}
	return resp.Url, nil
}

func (c *Client) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}
