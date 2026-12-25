// Package server implements the short-url gRPC service.
package server

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/log"
	"github.com/dinghen/PixLink/pkg/utils"
	"github.com/dinghen/PixLink/services/shorturl/proto"
	"github.com/dinghen/PixLink/services/shorturl/server/cache"
	"github.com/dinghen/PixLink/services/shorturl/server/data"
	goredis "github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type shortURLCache interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string, time.Duration) error
}

type shortUrlService struct {
	proto.UnimplementedShortUrlServer
	config            *config.Config
	log               log.ILogger
	kvCache           shortURLCache
	urlMapDataFactory data.UrlMapDataFactory
}

func NewService(cfg *config.Config, logger log.ILogger, c shortURLCache, df data.UrlMapDataFactory) proto.ShortUrlServer {
	return &shortUrlService{
		config:            cfg,
		log:               logger,
		kvCache:           c,
		urlMapDataFactory: df,
	}
}

func (s *shortUrlService) GetShortUrl(ctx context.Context, in *proto.Url) (*proto.Url, error) {
	if in == nil || in.Url == "" || !utils.IsUrl(in.Url) {
		return nil, status.Error(codes.InvalidArgument, "a valid URL is required")
	}
	if s.config == nil || s.kvCache == nil || s.urlMapDataFactory == nil {
		return nil, status.Error(codes.FailedPrecondition, "short-url service is not configured")
	}

	isPublic := in.IsPublic && in.UserID == 0
	if !isPublic && in.UserID == 0 {
		return nil, status.Error(codes.Unauthenticated, "a user ID is required for a private short URL")
	}
	store := s.urlMapDataFactory.NewUrlMapData(isPublic, in.UserID)
	entity, err := store.GetByOriginal(ctx, in.Url)
	if err != nil {
		s.log.Error(err)
		return nil, status.Error(codes.Internal, "could not read URL mapping")
	}
	if entity == nil {
		entity, err = store.Create(ctx, in.Url, time.Now().Unix())
		if errors.Is(err, data.ErrDuplicateMapping) {
			entity, err = store.GetByOriginal(ctx, in.Url)
		}
		if err != nil || entity == nil {
			s.log.Error(err)
			return nil, status.Error(codes.Internal, "could not create URL mapping")
		}
	}

	cacheKey := entity.ShortKey
	domain := s.config.ShortURL.ShortDomain
	if !isPublic {
		cacheKey = "user_" + cacheKey
		domain = s.config.ShortURL.UserShortDomain
	}
	if err := s.kvCache.Set(ctx, cacheKey, entity.OriginalUrl, cache.DefaultTTL); err != nil {
		s.log.Error(err)
		return nil, status.Error(codes.Unavailable, "short-url cache is unavailable")
	}
	shortURL := joinDomain(domain, entity.ShortKey)
	if !isPublic {
		shortURL = joinDomain(joinDomain(domain, strconv.FormatInt(in.UserID, 10)), entity.ShortKey)
	}
	return &proto.Url{Url: shortURL, UserID: in.UserID}, nil
}

func (s *shortUrlService) GetOriginalUrl(ctx context.Context, in *proto.ShortKey) (*proto.Url, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "a short key is required")
	}
	id, err := utils.ParseBase62(in.Key)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid short key")
	}
	if s.kvCache == nil || s.urlMapDataFactory == nil {
		return nil, status.Error(codes.FailedPrecondition, "short-url service is not configured")
	}

	isPublic := in.IsPublic && in.UserID == 0
	if !isPublic && in.UserID == 0 {
		return nil, status.Error(codes.Unauthenticated, "a user ID is required for a private short URL")
	}
	cacheKey := in.Key
	if !isPublic {
		cacheKey = "user_" + cacheKey
	}
	originalURL, err := s.kvCache.Get(ctx, cacheKey)
	if err != nil && !errors.Is(err, goredis.Nil) {
		s.log.Error(err)
		return nil, status.Error(codes.Unavailable, "short-url cache is unavailable")
	}

	store := s.urlMapDataFactory.NewUrlMapData(isPublic, in.UserID)
	if errors.Is(err, goredis.Nil) || originalURL == "" {
		entity, err := store.GetByID(ctx, id)
		if err != nil {
			s.log.Error(err)
			return nil, status.Error(codes.Internal, "could not read URL mapping")
		}
		if entity == nil || entity.OriginalUrl == "" {
			return nil, status.Error(codes.NotFound, "short URL was not found")
		}
		originalURL = entity.OriginalUrl
		if err := s.kvCache.Set(ctx, cacheKey, originalURL, cache.DefaultTTL); err != nil {
			s.log.Error(err)
			return nil, status.Error(codes.Unavailable, "short-url cache is unavailable")
		}
	}
	if err := store.IncrementTimes(ctx, id, 1, time.Now().Unix()); err != nil {
		s.log.Warn(err)
	}
	return &proto.Url{Url: originalURL, UserID: in.UserID}, nil
}

func joinDomain(domain, shortKey string) string {
	return strings.TrimRight(domain, "/") + "/" + shortKey
}
