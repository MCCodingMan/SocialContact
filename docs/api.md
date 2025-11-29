# 社交联系项目功能与接口文档

## 版本与前缀
- 基础前缀：`/api`
- 版本：`v1`
- 完整路由示例：`/api/v1/login`

## 认证说明
- 登录与注册无需携带 Token。
- 其他接口需在请求头携带 `Authorization: Bearer {token}`。
- Token 生成与校验：`HS256` + `exp`，黑名单实现登出（`internal/service/user.go:108`、`internal/service/auth.go:26`）。

## 通用响应结构
```json
{
  "code": 200,
  "msg": "success",
  "data": {"...": "..."}
}
```
- 成功响应：`code=200`，`msg` 可为 `success/自定义`（`internal/common/response/response.go:17`、`internal/common/response/response.go:21`）。
- 错误响应：`status` 为 HTTP 状态码，`msg` 为错误描述（`internal/common/response/errors.go:57`）。
- 常见错误码：`invalid_param/not_found/unauthorized/conflict/internal/business`（`internal/common/response/errors.go:19`）。

## 接口列表

### 注册
- 路径：`POST /api/v1/register`
- 请求体：
```json
{
  "username": "alice",
  "password": "123456"
}
```
- 成功：`200 {"code":200,"msg":"registered","data":null}`
- 失败：
  - `409 conflict: user already exists`
  - `400 invalid_param`
- 处理链：`router.user.go:35` → `service.user.go:32` → `data.user.go:38`

### 登录
- 路径：`POST /api/v1/login`
- 请求体：
```json
{
  "username": "alice",
  "password": "123456"
}
```
- 成功：`200 {"code":200,"msg":"success","data":{"token":"..."}}`
- 失败：
  - `401 unauthorized: invalid credentials`
  - `400 invalid_param`
- 处理链：`router.user.go:60` → `service.user.go:55` → `data.user.go:44` → `service.user.go:108`

### 获取资料（鉴权）
- 路径：`GET /api/v1/profile`
- 头部：`Authorization: Bearer {token}`
- 成功：`200 {"code":200,"msg":"success","data":{"id":1,"username":"alice"}}`
- 失败：
  - `401 unauthorized`
  - `404 not_found: user not found`
- 处理链：`router.user.go:83` → `router.router.go:37` → `service.auth.go:26` → `service.user.go:72`

### 登出（鉴权）
- 路径：`POST /api/v1/logout`
- 头部：`Authorization: Bearer {token}`
- 行为：将当前 Token 写入 Redis 黑名单，TTL 为剩余过期时间或默认（`internal/data/token.go:26`）。
- 成功：`200 {"code":200,"msg":"logged out","data":null}`
- 失败：`400 business: logout failed`
- 处理链：`router.user.go:98` → `service.user.go:77` → `data.token.go:26`

### 修改密码（鉴权）
- 路径：`POST /api/v1/password`
- 头部：`Authorization: Bearer {token}`
- 请求体：
```json
{
  "old_password": "123456",
  "new_password": "654321"
}
```
- 成功：`200 {"code":200,"msg":"password updated","data":null}`
- 失败：
  - `401 unauthorized: invalid credentials`
  - `404 not_found: user not found`
  - `400 invalid_param`
- 处理链：`router.user.go:108` → `service.user.go:125` → `data.user.go:67`

### 动态发布（鉴权）
- 路径：`POST /api/v1/posts`
- 头部：`Authorization: Bearer {token}`
- 请求体：
```json
{
  "content": "今天分享一款超好用的唇釉，颜色#M07",
  "media": [
    {"type": "image", "url": "https://cdn.example.com/imgs/a1.jpg", "order": 1},
    {"type": "video", "url": "https://cdn.example.com/videos/v1.mp4", "cover_url": "https://cdn.example.com/covers/v1.jpg", "duration": 12.3, "order": 2}
  ],
  "links": [
    {"type": "product", "url": "https://shop.example.com/item/12345"},
    {"type": "article", "url": "https://blog.example.com/p/abc"}
  ]
}
```
- 成功：
  - 审核中：`200 {"code":200,"msg":"success","data":{"id":1001,"status":"pending"}}`
  - 审核通过（同步或快速校验）：`200 {"code":200,"msg":"success","data":{"id":1001,"status":"approved"}}`
- 失败：
  - `401 unauthorized`
  - `400 invalid_param`
  - `429 rate_limited`
- 说明：文本敏感词与媒体安全审核触发后，内容初始状态为 `pending`，通过后转为 `approved`。

### 动态列表（公开）
- 路径：`GET /api/v1/posts?pageNum=&pageSize=`
- 排序：默认 `created_at DESC, id DESC`
- 响应项（单条）：
```json
{
  "id": 1001,
  "user": {"id": 77, "username": "alice"},
  "created_at": "2025-11-28T10:00:00Z",
  "excerpt": "今天分享一款超好用的唇釉...",
  "cover": {"type": "image", "url": "https://cdn.example.com/imgs/a1.jpg"},
  "stats": {"views": 1234, "likes": 80, "favorites": 12, "comments": 5}
}
```
- 过滤：仅返回 `status=approved` 的内容。

### 动态详情（公开）
- 路径：`GET /api/v1/posts/{id}`
- 响应体：
```json
{
  "id": 1001,
  "user": {"id": 77, "username": "alice"},
  "created_at": "2025-11-28T10:00:00Z",
  "content": "今天分享一款超好用的唇釉，颜色#M07",
  "media": [
    {"type": "image", "url": "https://cdn.example.com/imgs/a1.jpg", "width": 1080, "height": 1350},
    {"type": "video", "url": "https://cdn.example.com/videos/v1.mp4", "cover_url": "https://cdn.example.com/covers/v1.jpg", "duration": 12.3}
  ],
  "links": [
    {"type": "product", "url": "https://shop.example.com/item/12345", "title": "超显白唇釉", "is_valid": true}
  ],
  "stats": {"views": 1234, "likes": 80, "favorites": 12, "comments": 5}
}
```
- 行为：到达详情时进行浏览量统计（Redis `INCR post:{id}:views`）。

### 评论模块
- 主评列表（公开）：
  - 路径：`GET /api/v1/posts/{id}/comments?pageNum=&pageSize=`
  - 响应项：
```json
{
  "id": 9001,
  "user": {"id": 88, "username": "bob"},
  "content": "好看！",
  "level": 1,
  "created_at": "2025-11-28T11:00:00Z",
  "reply_preview": [{"id": 9002, "level": 2, "content": "同款已入"}]
}
```
- 回复列表（公开）：
  - 路径：`GET /api/v1/comments/{id}/replies?pageNum=&pageSize=`
- 发表评论（鉴权）：
  - 路径：`POST /api/v1/posts/{id}/comments`
  - 请求体：`{"content":"..."}`
- 发表回复（鉴权）：
  - 路径：`POST /api/v1/comments/{id}/replies`
  - 请求体：`{"content":"..."}`
- 约束：`level` 最大 3 级；内部通过 `parent_id` + `root_id` 形成层级。

### 交互模块（点赞/收藏，鉴权）
- 点赞：`POST /api/v1/posts/{id}/like`
- 取消点赞：`DELETE /api/v1/posts/{id}/like`
- 收藏：`POST /api/v1/posts/{id}/favorite`
- 取消收藏：`DELETE /api/v1/posts/{id}/favorite`
- 用户交互列表（可选，鉴权）：
  - `GET /api/v1/users/{id}/likes?pageNum=&pageSize=`
  - `GET /api/v1/users/{id}/favorites?pageNum=&pageSize=`

## 错误码补充
- `rate_limited`：访问受限，返回 `429`
- `review_pending`：内容审核中，部分操作受限
- `review_failed`：内容审核未通过
- `forbidden`：操作不允许（越权或状态不允许）

## 参数校验要点
- 文本：最大长度（例如 2000），禁止仅表情/空白内容
- 媒体：数量上限（例如最多 9 图、1 视频），`url` 必须为 `http/https`
- 链接：`type ∈ {product, article, other}`，`url` 需有效可达（服务端可异步探测）

## 示例请求（新增模块）
```bash
# 发布动态
curl -X POST http://localhost:8080/api/v1/posts \
  -H 'Authorization: Bearer TOKEN' \
  -H 'Content-Type: application/json' \
  -d '{
    "content":"今天分享一款超好用的唇釉",
    "media":[{"type":"image","url":"https://cdn.example.com/a1.jpg"}],
    "links":[{"type":"product","url":"https://shop.example.com/item/12345"}]
  }'

# 动态列表
curl 'http://localhost:8080/api/v1/posts?pageNum=1&pageSize=10'

# 动态详情
curl 'http://localhost:8080/api/v1/posts/1001'

# 发表评论
curl -X POST 'http://localhost:8080/api/v1/posts/1001/comments' \
  -H 'Authorization: Bearer TOKEN' \
  -H 'Content-Type: application/json' \
  -d '{"content":"好看！"}'

# 回复评论
curl -X POST 'http://localhost:8080/api/v1/comments/9001/replies' \
  -H 'Authorization: Bearer TOKEN' \
  -H 'Content-Type: application/json' \
  -d '{"content":"同款已入"}'

# 点赞
curl -X POST 'http://localhost:8080/api/v1/posts/1001/like' \
  -H 'Authorization: Bearer TOKEN'
```

## 认证中间件流程（序列图）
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
  A->>A: jwt.Parse + 校验 + claims(user_id)
  A-->>M: userID
  M->>M: ctx.Set(userID, token)
  M-->>C: next()
```

## 业务类关系（类图）
```mermaid
classDiagram
  class UserRouter {
    - userSvc: UserService
    - verifier: TokenVerifier
    + Login(ctx)
    + Register(ctx)
    + GetProfile(ctx)
    + Logout(ctx)
    + ChangePassword(ctx)
  }
  class UserService {
    - repo: UserRepo
    - tokenRepo: TokenRepo
    - conf: Auth
  }
  class AuthService {
    - tokenRepo: TokenRepo
    - conf: Auth
  }
  UserRouter ..> UserService
  UserRouter ..> TokenVerifier
  UserService ..> UserRepo
  UserService ..> TokenRepo
```

## 示例请求
```bash
# 注册
curl -X POST http://localhost:8080/api/v1/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"123456"}'

# 登录
curl -X POST http://localhost:8080/api/v1/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"123456"}'
# 假设返回 token=TOKEN

# 获取资料
curl http://localhost:8080/api/v1/profile \
  -H 'Authorization: Bearer TOKEN'

# 修改密码
curl -X POST http://localhost:8080/api/v1/password \
  -H 'Authorization: Bearer TOKEN' \
  -H 'Content-Type: application/json' \
  -d '{"old_password":"123456","new_password":"654321"}'

# 登出
curl -X POST http://localhost:8080/api/v1/logout \
  -H 'Authorization: Bearer TOKEN'
```

## 约束与注意事项
- 用户名唯一（`gorm` 唯一索引，`internal/data/user.go:14`）。
- 密码需足够复杂，建议在路由层加入长度/复杂度校验（可扩展）。
- Token 失效与登出均会导致 `401`，客户端需处理刷新或重登录。
- 未实现速率限制与多租户，如需可在中间件层扩展。
