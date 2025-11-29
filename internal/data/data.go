// Package data 提供数据库与缓存的访问封装及各仓库实现。
package data

import (
	"context"
	"socialcontact/internal/conf"
	"time"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// ProviderSet 是数据层依赖提供者集合。
var ProviderSet = wire.NewSet(NewData, NewGreeterRepo, NewUserRepo, NewTokenRepo, NewPostRepo, NewMediaRepo, NewLinkRepo, NewCommentRepo, NewInteractionRepo, NewStatsRepo)

// Data 封装底层数据资源，包括 GORM DB 与 Redis 客户端。
type Data struct {
    db  *gorm.DB
    rdb *redis.Client
}

// NewData 根据配置初始化数据库与缓存客户端，并执行数据迁移。
func NewData(c *conf.Data) (*Data, error) {
    var dialector gorm.Dialector
    if c.Database.Driver == "mysql" {
        dialector = mysql.Open(c.Database.Source)
    } else {
        dialector = sqlite.Open(c.Database.Source)
    }

	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, err
	}
    if err := db.AutoMigrate(&User{}, &Post{}, &Media{}, &PostLink{}, &Comment{}, &Like{}, &Favorite{}, &PostStats{}); err != nil {
        return nil, err
    }

    rt, err := time.ParseDuration(c.Redis.ReadTimeout)
    if err != nil {
        rt = 0
    }
    wt, err := time.ParseDuration(c.Redis.WriteTimeout)
    if err != nil {
        wt = 0
    }
    rdb := redis.NewClient(&redis.Options{
        Addr:         c.Redis.Addr,
        Password:     c.Redis.Password,
        DB:           c.Redis.Db,
        ReadTimeout:  rt,
        WriteTimeout: wt,
    })

    ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
    defer cancel()
    if err := rdb.Ping(ctx).Err(); err != nil {
        rdb = nil
    }

    return &Data{db: db, rdb: rdb}, nil
}

func (d *Data) DB() *gorm.DB { return d.db }
func (d *Data) RDB() *redis.Client { return d.rdb }

// GreeterRepo 示例仓库，演示简单读操作。
type GreeterRepo struct {
    data *Data
}

// NewGreeterRepo 创建 GreeterRepo。
func NewGreeterRepo(data *Data) *GreeterRepo {
    return &GreeterRepo{
        data: data,
    }
}

// SayHello 返回问候语。
func (r *GreeterRepo) SayHello(name string) string {
    return "Hello " + name
}
