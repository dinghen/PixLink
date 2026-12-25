// Package server implements the short-url gRPC service.
package server

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/log"
	"github.com/dinghen/PixLink/pkg/utils"
	"github.com/dinghen/PixLink/pkg/zerror"
	"github.com/dinghen/PixLink/services/shorturl/proto"
	"github.com/dinghen/PixLink/services/shorturl/server/cache"
	"github.com/dinghen/PixLink/services/shorturl/server/data"
	goredis "github.com/redis/go-redis/v9"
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

// 长链转为短链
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

// 短链ID转为长链
func (s *shortUrlService) GetOriginalUrl(ctx context.Context, in *proto.ShortKey) (*proto.Url, error) {
	isPublic := in.IsPublic
	if in.Key == "" {
		err := zerror.NewByMsg("参数检查失败")
		s.log.Error(err)
		return nil, err
	}
	id := utils.ToBase10(in.Key)
	if id == 0 {
		err := zerror.NewByMsg("参数检查失败")
		s.log.Error(err)
		return nil, err
	}

	keyPrefix := ""
	if !isPublic {
		keyPrefix = "user_"
	}
	key := keyPrefix + in.Key

	originalUrl, err := s.kvCache.Get(ctx, key)
	if err != nil && !errors.Is(err, goredis.Nil) {
		s.log.Error(err)
		return nil, err
	}

	store := s.urlMapDataFactory.NewUrlMapData(isPublic)
	if originalUrl == "" {
		if err := s.idFilter(ctx, id, isPublic); err != nil {
			s.log.Error(err)
			return nil, err
		}
		entity, err := store.GetByID(id)
		if err != nil {
			s.log.Error(err)
			return nil, err
		}
		if entity == nil {
			entity = &data.UrlMapEntity{}
		}
		originalUrl = entity.OriginalUrl
	}

	if err := s.kvCache.Set(ctx, key, originalUrl, cache.DefaultTTL); err != nil {
		s.log.Error(err)
		return nil, err
	}
	if err := store.IncrementTimes(id, 1, time.Now().Unix()); err != nil {
		s.log.Warn(err)
	}
	return &proto.Url{
		Url:    originalUrl,
		UserID: in.UserID,
	}, nil
}

func (s *shortUrlService) idFilter(ctx context.Context, id int64, isPublic bool) error {
	key := "url_map_max_id"
	if !isPublic {
		key = "url_map_user_max_id"
	}
	idStr, err := s.kvCache.Get(ctx, key)
	if err != nil && !errors.Is(err, goredis.Nil) {
		s.log.Error(err)
		return err
	}
	var res int64
	if idStr != "" {
		res, err = strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			s.log.Error(err)
			return err
		}
	}
	if res < id {
		err = zerror.NewByMsg("短链非法")
		s.log.Error(err)
		return err
	}
	return nil
}
