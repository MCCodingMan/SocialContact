// Package conf 负责配置加载与配置结构定义。
package conf

import (
	"github.com/spf13/viper"
)

// Config 定义应用整体配置，包含服务、数据、日志与鉴权配置。
type Config struct {
    Server *Server
    Data   *Data
    Log    *Log
    Auth   *Auth
    TraceBuddy *TraceBuddy
}

// Auth 定义鉴权相关配置，例如 JWT 密钥与过期时长。
type Auth struct {
    JWTSecret      string
    ExpireDuration string
}

// Log 定义日志级别与编码格式。
type Log struct {
    Level    string
    Encoding string
}

// Server 定义服务端相关配置。
type Server struct {
    Http *Http
}

// Http 定义 HTTP 服务监听地址与超时时间。
type Http struct {
    Addr    string
    Timeout string
}

// Data 定义数据源配置，包括数据库与缓存。
type Data struct {
    Database *Database
    Redis    *Redis
}

// Database 定义数据库驱动与连接源。
type Database struct {
    Driver string
    Source string
}

// Redis 定义 Redis 连接与读写超时配置。
type Redis struct {
    Addr         string
    Password     string
    Db           int
    ReadTimeout  string
    WriteTimeout string
}

// TraceBuddy 定义第三方日志系统配置。
type TraceBuddy struct {
    Enable      bool
    PostgresDSN string
    BufferSize  int
}

// Load 从指定路径加载 YAML 配置并解析为 Config。
func Load(path string) (*Config, error) {
    v := viper.New()
    v.SetConfigFile(path)
    v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, err
	}

	return &c, nil
}
