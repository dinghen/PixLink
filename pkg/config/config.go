package config

import (
	"log"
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
	AccessToken     string `mapstructure:"accessToken"`
	ShortDomain     string `mapstructure:"shortDomain"`
	UserShortDomain string `mapstructure:"userShortDomain"`
}

var currentCfg atomic.Pointer[Config]

func InitConfig(configPath string, filetype ...string) {
	v := viper.New()
	v.SetConfigFile(configPath)

	if len(filetype) > 0 && filetype[0] != "" {
		v.SetConfigType(filetype[0])
	}

	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("fatal error config file: %v", err)
	}

	cfg := new(Config)
	if err := v.Unmarshal(cfg); err != nil {
		log.Fatalf("Failed to parse the configuration file: %v", err)
	}

	currentCfg.Store(cfg)
}

func GetConfig() *Config {
	return currentCfg.Load()
}
