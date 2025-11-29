# 社交联系项目架构文档

## 概览
- 项目类型：后端服务（Go + Gin + GORM + Redis），提供基础用户注册/登录、鉴权与资料查询能力。
- 架构风格：分层架构与模块化路由，依赖注入装配。
- 关键模块：`conf` 配置、`data` 数据访问、`service` 业务逻辑、`router/server` 接口层、`logger/common` 通用支持。

## 目录结构
```
cmd/server/
  main.go              # 入口、优雅关闭
  wire.go              # Wire 注入定义
  wire_gen.go          # Wire 生成代码
internal/
  conf/conf.go         # 配置结构与加载
  data/                # 数据层，DB/Redis 与仓库
    data.go            # 初始化与迁移
    user.go            # 用户实体与仓库
    token.go           # 令牌黑名单仓库
  service/             # 业务层
    user.go            # 用户业务
    auth.go            # 鉴权校验
    greeter.go         # 示例服务与 ProviderSet
  router/              # 路由层
    router.go          # 引擎与中间件协议
    user.go            # 用户路由与处理器
  server/              # HTTP 服务器装配
    http.go            # 服务器与挂载
    handler.go         # 模块 Handler 聚合
  common/response/     # 响应与错误封装
  logger/logger.go     # zap 日志
configs/
  config.yaml          # 本地配置（sqlite）
  config.docker.yaml   # 容器配置（mysql）
Dockerfile
docker-compose.yaml
```

## 技术栈
- Web：`github.com/gin-gonic/gin`
- ORM：`gorm.io/gorm`（`sqlite`/`mysql`）
- 缓存：`github.com/redis/go-redis/v9`
- 配置：`github.com/spf13/viper`
- 注入：`github.com/google/wire`
- JWT：`github.com/golang-jwt/jwt/v5`
- 日志：`go.uber.org/zap`
- 可观测：TraceBuddy（HTTP 请求异步采集）

## 分层与依赖关系
- `internal/conf`：声明 `Config` 并加载 YAML（`internal/conf/conf.go:69`）。
- `internal/data`：初始化 GORM/Redis，提供 `UserRepo` 与 `TokenRepo`（`internal/data/data.go:24`、`internal/data/user.go:38`、`internal/data/token.go:26`）。
- `internal/service`：`UserService` 与 `AuthService` 实现核心业务（`internal/service/user.go:32`、`internal/service/auth.go:26`）。
- `internal/router`：模块化路由与 `AuthMiddleware`（`internal/router/user.go:22`、`internal/router/router.go:37`）。
- `internal/server`：创建 Gin 引擎、挂载模块、注册日志与 TraceBuddy（`internal/server/http.go:15`、`internal/server/http.go:40`）。
- `cmd/server`：应用入口、Wire 注入（`cmd/server/main.go:17`、`cmd/server/wire.go:20`、`cmd/server/wire_gen.go:19`）。

## 依赖注入装配
- Wire 入口：`initApp` 将 `data.ProviderSet/service.ProviderSet/server.ProviderSet/logger.ProviderSet` 组装为 `*http.Server`（`cmd/server/wire.go:20`）。
- 生成代码：`wire_gen.go` 内按顺序创建 `Data → Repos → Services → Handlers → Logger → HTTP Server`（`cmd/server/wire_gen.go:19`）。

## 请求生命周期
```mermaid
sequenceDiagram
  autonumber
  participant C as Client
  participant Gin as Gin Engine
  participant MW as Middlewares
  participant R as Router(UserRouter)
  participant S as UserService
  participant Repo as UserRepo

  C->>Gin: HTTP Request
  Gin->>MW: CORS, Recovery, Logging
  MW-->>Gin: next
  Gin->>R: 路由分发 /api/v1/*
  R->>S: 业务调用
  S->>Repo: 数据访问
  Repo-->>S: 模型/结果
  S-->>R: 业务结果
  R-->>C: JSON 响应
```

## 登录流程序列图
```mermaid
sequenceDiagram
  autonumber
  participant C as Client
  participant R as Router(UserRouter)
  participant S as UserService
  participant UR as UserRepo

  C->>R: POST /api/v1/login {username,password}
  R->>S: Login(username, password)
  S->>UR: GetByUsername(ctx, username)
  UR-->>S: User | nil
  S->>S: bcrypt.Compare(密码校验)
  S->>S: generateToken(HS256, exp)
  S-->>R: token
  R-->>C: 200 {token}
```

## 鉴权中间件序列图
```mermaid
sequenceDiagram
  autonumber
  participant C as Client
  participant M as AuthMiddleware
  participant A as AuthService
  participant TR as TokenRepo

  C->>M: Authorization: Bearer token
  M->>A: VerifyToken(ctx, token)
  A->>TR: IsBlacklisted(ctx, token)
  TR-->>A: bool
  A->>A: jwt.Parse+签名校验+exp检查
  A-->>M: userID
  M->>M: ctx.Set(userID, token)
  M-->>C: next()
```

## 业务类图
```mermaid
classDiagram
  class UserService {
    - repo: UserRepo
    - tokenRepo: TokenRepo
    - conf: Auth
    + Register(ctx, username, password) error
    + Login(ctx, username, password) string
    + GetProfile(ctx, userID) User?
    + Logout(ctx, token) error
    + ChangePassword(ctx, userID, old, new) error
  }
  class AuthService {
    - tokenRepo: TokenRepo
    - conf: Auth
    + VerifyToken(ctx, token) uint
  }
  class Data {
    - db: gorm.DB
    - rdb: redis.Client
  }
  interface UserRepo {
    + Create(ctx, user) error
    + GetByUsername(ctx, username) User?
    + GetByID(ctx, id) User?
    + UpdatePassword(ctx, id, hashed) error
  }
  class tokenRepo {
    + Blacklist(ctx, token, ttl) error
    + IsBlacklisted(ctx, token) bool
  }
  class UserRouter {
    - userSvc: UserService
    - verifier: TokenVerifier
  }
  class TokenVerifier {
    <<interface>>
    + VerifyToken(ctx, token) uint
  }
  UserService ..> UserRepo
  UserService ..> TokenRepo
  AuthService ..> TokenRepo
  tokenRepo ..> Data
  UserRepo ..> Data
  UserRouter ..> UserService
  UserRouter ..> TokenVerifier
```

## 架构组件图
```mermaid
graph LR
  Client -->|HTTP| Gin[Gin Engine]
  Gin --> Router[Router Modules]
  Router --> Service[Business Services]
  Service --> Data[Data Layer]
  Data --> DB[(GORM: sqlite/mysql)]
  Data --> Redis[(Redis)]
  Service --> AuthService
  Server[HTTP Server] --> Logger[zap]
  Server --> TraceBuddy[Async HTTP Logs]
  Conf[Config(viper)] --> Server
  Conf --> Data
  Conf --> Service
```

## 数据模型
- `User`
  - 字段：`ID`、`Username(unique)`、`Password(hashed)`（`internal/data/user.go:12`）
  - 迁移：启动时自动迁移（`internal/data/data.go:37`）
- Token 黑名单：Redis 键 `bl:{token}`，TTL 为剩余过期时间或默认过期（`internal/data/token.go:26`）

## 内容模块 ER 图
```mermaid
erDiagram
  USER ||--o{ POST : creates
  POST ||--o{ MEDIA : has
  POST ||--o{ COMMENT : has
  COMMENT ||--o{ COMMENT : replies
  POST ||--o{ POST_LINK : references
  POST ||--o{ LIKE : liked_by
  POST ||--o{ FAVORITE : favorited_by
  POST ||--|| POST_STATS : aggregates

  USER {
    uint id PK
    string username
    string password
  }
  POST {
    uint id PK
    uint user_id FK
    text content
    string status  // pending|approved|rejected
    datetime created_at
    datetime updated_at
  }
  MEDIA {
    uint id PK
    uint post_id FK
    string type // image|video
    string url
    string cover_url
    int width
    int height
    float duration
    int order
    int size
    string mime
    string hash
  }
  COMMENT {
    uint id PK
    uint post_id FK
    uint user_id FK
    text content
    uint parent_id
    uint root_id
    int level // 1..3
    string status // normal|deleted|hidden
    datetime created_at
  }
  POST_LINK {
    uint id PK
    uint post_id FK
    string type // product|article|other
    string url
    string title
    json meta_json
    bool is_valid
  }
  LIKE {
    uint id PK
    uint post_id FK
    uint user_id FK
    datetime created_at
  }
  FAVORITE {
    uint id PK
    uint post_id FK
    uint user_id FK
    datetime created_at
  }
  POST_STATS {
    uint post_id PK
    int views
    int likes
    int favorites
    int comments
  }
```

## 发布与审核时序
```mermaid
sequenceDiagram
  autonumber
  participant C as Client
  participant R as Router(PostRouter)
  participant S as PostService
  participant Rev as ReviewService
  participant Repo as PostRepo

  C->>R: POST /api/v1/posts {content, media, links}
  R->>S: CreatePost(ctx, req)
  S->>Repo: Save(ctx, post{status=pending})
  Repo-->>S: id
  S->>Rev: AsyncReview(id)
  S-->>R: 200 {id,status=pending}
  Rev->>Rev: 检测(文本敏感词/图片/视频)
  Rev->>Repo: UpdateStatus(id, approved|rejected)
```

## 浏览量统计时序
```mermaid
sequenceDiagram
  autonumber
  participant C as Client
  participant R as Router(PostRouter)
  participant S as PostService
  participant Redis as Redis
  participant Repo as PostStatsRepo

  C->>R: GET /api/v1/posts/{id}
  R->>S: GetPost(ctx, id)
  S->>Redis: INCR post:{id}:views
  Redis-->>S: views
  S-->>R: Post+Stats
  Note over Repo: 定时任务批量合并 Redis 计数到 DB
```

## 模块与装配建议
- 数据层：`internal/data/{post,media,comment,interaction,link,post_stats}.go`
- 业务层：`internal/service/{post,comment,media,interaction,review}.go`
- 路由层：`internal/router/{post,comment,interaction}.go`
- 装配：在 `cmd/server/wire.go` ProviderSet 中加入新模块，`internal/server/handler.go` 聚合挂载。

## 配置项说明
- `server.http.addr` / `timeout`：监听地址与读写超时（`configs/config.yaml:1`）
- `data.database.driver/source`：`sqlite/mysql` 与 DSN（`configs/config.yaml:6`、`configs/config.docker.yaml:6`）
- `data.redis.addr/password/db/timeout`：Redis 连接（`configs/config.yaml:10`）
- `auth.jwt_secret/expire_duration`：JWT 密钥与过期时长（`configs/config.yaml:18`）
- `log.level/encoding`：日志等级与编码（`configs/config.yaml:22`）
- `tracebuddy.*`：开启与 Postgres DSN、缓存大小（`configs/config.yaml:25`）

## 错误与响应
- 成功：`Resp{code:200,msg:"success",data}`（`internal/common/response/response.go:11`）
- 错误：统一 `AppError` 写出，含 `status/code/msg`（`internal/common/response/errors.go:19`、`internal/common/response/errors.go:57`）
- 常见错误码：`invalid_param/not_found/unauthorized/conflict/internal/business`

## 安全策略
- 密码：`bcrypt` 哈希存储与校验（`internal/service/user.go:42`、`internal/service/user.go:65`）
- Token：`HS256`、`exp`、黑名单登出（`internal/service/user.go:121`、`internal/service/user.go:88`）
- 中间件：缺失或非法 Token 返回 `401`（`internal/router/router.go:46`、`internal/router/router.go:50`）

## 日志与可观测性
- 请求日志：记录 `path/method`（`internal/server/http.go:22`）
- TraceBuddy：HTTP 请求异步采集，中间件挂载与关闭钩子（`internal/server/http.go:25`、`internal/server/http.go:52`）
- zap：按配置初始化（`internal/logger/logger.go:16`）

## 部署与运行
- 本地：`configs/config.yaml`（默认 `sqlite + 本地 redis`）
- 容器：`docker-compose.yaml` 启动 `app/mysql/redis/tracebuddy-pg`，端口 `8000`（容器）
- 优雅关闭：捕获 `SIGINT/SIGTERM`，`Shutdown(ctx)`（`cmd/server/main.go:41`、`cmd/server/main.go:44`）

## 扩展建议
- 模块扩展：联系人、消息、群组等，沿用当前分层与模块化路由。
- 鉴权增强：加入刷新 Token，短期访问 Token + 长期刷新 Token。
- 可观测：在业务层加入结构化事件与指标，结合 TraceBuddy 聚合分析。
- 测试：为 `service/router` 编写表驱动单元测试并接入 CI。
