package redis

import (
	"fmt"
	"sync"
	"time"

	"github.com/dinghen/PixLink/pkg/config"
	"github.com/redis/go-redis/v9"
)

var (
	once   sync.Once
	client *redis.Client
)

func InitRedis(cnf config.Config) {
	once.Do(func() {
		client = redis.NewClient(&redis.Options{
			Addr:     fmt.Sprintf("%s:%d", cnf.Redis.Host, cnf.Redis.Port),
			Password: cnf.Redis.Pwd,

			// 连接池调优（按需开启）
			PoolSize:        50,               // 最大连接数，默认 GOMAXPROCS*10
			MinIdleConns:    10,               // 预热空闲连接，避免冷启动抖动
			ConnMaxLifetime: 30 * time.Minute, // 连接最长存活，配合数据库/中间件超时
			ConnMaxIdleTime: 5 * time.Minute,  // 空闲连接回收
		})
	})
}

func GetClient() *redis.Client {
	return client
}

func Close() error {
	if client == nil {
		return nil
	}
	err := client.Close()
	client = nil
	return err
}
