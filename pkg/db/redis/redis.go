package redis

import (
	"fmt"
	"net"

	"github.com/dinghen/PixLink/pkg/config"
	goredis "github.com/redis/go-redis/v9"
)

// NewClient creates one go-redis client. The caller owns and closes it.
func NewClient(cnf *config.Config) (*goredis.Client, error) {
	if cnf == nil {
		return nil, fmt.Errorf("redis config is nil")
	}
	if cnf.Redis.Host == "" || cnf.Redis.Port < 1 || cnf.Redis.Port > 65535 {
		return nil, fmt.Errorf("invalid redis address %q:%d", cnf.Redis.Host, cnf.Redis.Port)
	}
	return goredis.NewClient(&goredis.Options{
		Addr:     net.JoinHostPort(cnf.Redis.Host, fmt.Sprint(cnf.Redis.Port)),
		Password: cnf.Redis.Pwd,
	}), nil
}
