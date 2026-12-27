package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync/atomic"

	"github.com/spf13/viper"
)

// Config 全局配置根结构体
type Config struct {
	Http     HttpConfig     `mapstructure:"http"`
	Mysql    MysqlConfig    `mapstructure:"mysql"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Log      LogConfig      `mapstructure:"log"`
	Cos      CosConfig      `mapstructure:"cos"`
	DependOn DependOnConfig `mapstructure:"dependOn"`
	ShortURL ShortURLConfig `mapstructure:"shortUrl"`
	Jwt      JwtConfig      `mapstructure:"jwt"`
}

// JwtConfig signs user session tokens issued by the user center.
type JwtConfig struct {
	HashKey string `mapstructure:"hashKey"`
}

// HttpConfig HTTP 服务配置
type HttpConfig struct {
	IP   string `mapstructure:"ip"`
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

// MysqlConfig MySQL 数据库配置
type MysqlConfig struct {
	DSN         string `mapstructure:"dsn"`
	MaxLifeTime int    `mapstructure:"maxlifetime"`
	MaxOpenConn int    `mapstructure:"maxopenconn"`
	MaxIdleConn int    `mapstructure:"maxidleconn"`
}

// RedisConfig Redis 缓存配置
type RedisConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	Pwd  string `mapstructure:"pwd"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level   string `mapstructure:"level"`
	LogPath string `mapstructure:"logPath"`
}

// CosConfig 对象存储配置
type CosConfig struct {
	SecretId  string `mapstructure:"secretid"`
	SecretKey string `mapstructure:"secretkey"`
	CDNDomain string `mapstructure:"cdndomain"`
	BucketUrl string `mapstructure:"bucketurl"`
}

// DependOnConfig 依赖服务配置
type DependOnConfig struct {
	ShortUrl ShortUrlConfig `mapstructure:"shortUrl"`
	User     UserConfig     `mapstructure:"user"`
}

// ShortUrlConfig 短链服务依赖
type ShortUrlConfig struct {
	Address     string `mapstructure:"address"`
	AccessToken string `mapstructure:"accesstoken"`
}

// UserConfig 用户服务依赖
type UserConfig struct {
	Address string `mapstructure:"address"`
}

type ShortURLConfig struct {
	AccessToken       string `mapstructure:"accessToken"`
	ShortDomain       string `mapstructure:"shortDomain"`
	UserShortDomain   string `mapstructure:"userShortDomain"`
	ListenAddress     string `mapstructure:"listenAddress"`
	HTTPListenAddress string `mapstructure:"httpListenAddress"`
}

var currentCfg atomic.Pointer[Config]

func InitConfig(configPath string, filetype ...string) {
	cfg, err := Load(configPath, filetype...)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	SetCurrent(cfg)
}

func SetCurrent(cfg *Config) {
	if cfg == nil {
		panic("config: cannot set a nil configuration")
	}
	currentCfg.Store(cfg)
}

// Load reads a configuration file without changing package-global state.
func Load(configPath string, filetype ...string) (*Config, error) {
	if configPath == "" {
		return nil, fmt.Errorf("config path is empty")
	}
	v := viper.New()
	v.SetConfigFile(configPath)

	if len(filetype) > 0 && filetype[0] != "" {
		v.SetConfigType(filetype[0])
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config %q: %w", configPath, err)
	}

	cfg := new(Config)
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", configPath, err)
	}
	if err := applyEnvironment(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func applyEnvironment(cfg *Config) error {
	setString := func(name string, target *string) {
		if value, ok := os.LookupEnv(name); ok {
			*target = value
		}
	}
	setString("PIXLINK_MYSQL_DSN", &cfg.Mysql.DSN)
	setString("PIXLINK_REDIS_HOST", &cfg.Redis.Host)
	setString("PIXLINK_REDIS_PASSWORD", &cfg.Redis.Pwd)
	setString("PIXLINK_COS_SECRET_ID", &cfg.Cos.SecretId)
	setString("PIXLINK_COS_SECRET_KEY", &cfg.Cos.SecretKey)
	setString("PIXLINK_COS_BUCKET_URL", &cfg.Cos.BucketUrl)
	setString("PIXLINK_COS_CDN_DOMAIN", &cfg.Cos.CDNDomain)
	setString("PIXLINK_DEPENDON_USER_ADDRESS", &cfg.DependOn.User.Address)
	setString("PIXLINK_DEPENDON_SHORTURL_ADDRESS", &cfg.DependOn.ShortUrl.Address)
	setString("PIXLINK_DEPENDON_SHORTURL_ACCESS_TOKEN", &cfg.DependOn.ShortUrl.AccessToken)
	setString("PIXLINK_SHORTURL_ACCESS_TOKEN", &cfg.ShortURL.AccessToken)
	setString("PIXLINK_SHORTURL_SHORT_DOMAIN", &cfg.ShortURL.ShortDomain)
	setString("PIXLINK_SHORTURL_USER_SHORT_DOMAIN", &cfg.ShortURL.UserShortDomain)
	setString("PIXLINK_SHORTURL_LISTEN_ADDRESS", &cfg.ShortURL.ListenAddress)
	setString("PIXLINK_SHORTURL_HTTP_LISTEN_ADDRESS", &cfg.ShortURL.HTTPListenAddress)
	setString("PIXLINK_JWT_HASH_KEY", &cfg.Jwt.HashKey)
	setString("PIXLINK_HTTP_IP", &cfg.Http.IP)

	if value, ok := os.LookupEnv("PIXLINK_REDIS_PORT"); ok {
		port, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("PIXLINK_REDIS_PORT must be an integer: %w", err)
		}
		cfg.Redis.Port = port
	}
	if value, ok := os.LookupEnv("PIXLINK_HTTP_PORT"); ok {
		port, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("PIXLINK_HTTP_PORT must be an integer: %w", err)
		}
		cfg.Http.Port = port
	}
	return nil
}

func GetConfig() *Config {
	return currentCfg.Load()
}
