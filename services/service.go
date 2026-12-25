package services

import (
	"context"

	"google.golang.org/grpc/metadata"
)

func AppendBearerTokenToContext(ctx context.Context, accessToken string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+accessToken)
}
