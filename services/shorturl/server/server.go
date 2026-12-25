// Package server implements the short-url gRPC service.
package server

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/log"
	"github.com/dinghen/PixLink/pkg/utils"
	"github.com/dinghen/PixLink/pkg/zerror"
	"github.com/dinghen/PixLink/services/shorturl/proto"
	"github.com/dinghen/PixLink/services/shorturl/server/cache"
	"github.com/dinghen/PixLink/services/shorturl/server/data"
)

type shortURLCache interface {
	Get(ctx context.Context, string2 string) (string, error)
	Set(ctx context.Context, string2 string, string3 string, duration time.Duration) error
}

type shortUrlService struct {
	proto.UnimplementedShortUrlServer // ← 关键：嵌入生成的“未实现”基类
	config                            *config.Config
	log                               log.ILogger
	kvCache                           shortURLCache
	urlMapDataFactory                 data.UrlMapDataFactory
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
	isPublic := in.IsPublic
	if in.UserID != 0 {
		isPublic = false
	}

	if in.Url == "" || !utils.IsUrl(in.Url) {
		err := zerror.NewByMsg("参数检查失败")
		s.log.Error(err)
		return nil, err
	}

	store := s.urlMapDataFactory.NewUrlMapData(isPublic)
	entity, err := store.GetByOriginal(in.Url)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		s.log.Error(err)
		return nil, err
	}

	if entity == nil || entity.ShortKey == "" {
		now := time.Now().Unix()
		id, err := store.GenerateID(in.UserID, now)
		if err != nil {
			s.log.Error(err)
			return nil, err
		}
		entity = &data.UrlMapEntity{
			ID:          id,
			ShortKey:    utils.ToBase62(id),
			OriginalUrl: in.Url, // 只在新建时赋值
			UpdateAt:    now,
		}
		if err := store.Update(*entity); err != nil {
			s.log.Error(err)
			return nil, err
		}
	}

	keyPrefix := ""
	domain := s.config.ShortURL.ShortDomain
	if !isPublic {
		keyPrefix = "user_"
		domain = s.config.ShortURL.UserShortDomain
	}

	key := keyPrefix + entity.ShortKey
	if err := s.kvCache.Set(ctx, key, entity.OriginalUrl, cache.DefaultTTL); err != nil {
		s.log.Error(err)
		return nil, err
	}

	return &proto.Url{
		Url:    domain + entity.ShortKey,
		UserID: in.UserID,
	}, nil
}
