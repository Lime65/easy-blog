# 极简博客 · Gin 练习开发计划

> 目标：用一个能真正跑起来的极简博客，把 Gin 的核心用法（路由 / 参数绑定 / 中间件 / 模板 / 错误处理 / 测试）全部走一遍。
> 原则：**先跑通闭环，再重构分层，最后补工程化**。不要一开始就上分层架构，容易在目录结构里迷路。

---

## 0. 现状盘点

| 已有 | 状态 | 说明 |
| --- | --- | --- |
| `go.mod`（module `blog`, go 1.27） | ✅ | 已有 viper、gorm、gorm sqlite |
| `config/config.go` | ✅ | viper 读取 `./config/config.yaml`，`AppConfig` 全局变量 |
| `config/config.yaml` | ⚠️ | `dsn` 是 MySQL 格式，但代码用的是 SQLite 驱动 |
| `config/db.go` | ⚠️ | `InitDB()` 没把 `*gorm.DB` 存下来，没做迁移，`main` 也没调用 |
| `main.go` | ⚠️ | 只打印 DSN，没有 HTTP server |
| Gin | ❌ | 还没引入 |
| git 仓库 | ❌ | 还没 `git init` |

### 动手前先修 3 个坑（预计 20 分钟）

1. **DSN 与驱动不匹配**：`config.yaml` 里写的是 `user:pass@tcp(127.0.0.1:3306)/dbname`，SQLite 解析不了。练习阶段用 SQLite 最省事，改成：
   ```yaml
   database:
     dsn: "blog.db?_busy_timeout=5000&_journal_mode=WAL&_foreign_keys=1"
   ```
   或者你确实想连 MySQL，就把 `config/db.go` 换成 `gorm.io/driver/mysql`，二选一，别混。
2. **`InitDB` 没有返回值/全局变量**：改成
   ```go
   var DB *gorm.DB
   func InitDB() { DB, err = gorm.Open(...) }
   ```
   并在后续阶段用 `config.DB` 访问。更规范的做法是让 `InitDB() (*gorm.DB, error)` 返回，由 `main` 往下传（依赖注入），这一步放到阶段 6 重构时再做。
3. **`main` 里没调用 `InitDB`**：加上，并按 `AppConfig.App.Port` 启动 Gin。

顺带：`git init` + 第一次 commit，之后每个里程碑打一个 commit 或 tag，方便回滚对比。

---

## 1. 范围定义（MVP）

**做什么**

- 游客：文章列表（分页）、文章详情、按标签筛选、关于页
- 作者（只有你自己）：登录、新建 / 编辑 / 删除文章、草稿与发布切换
- Markdown 写作，服务端渲染成 HTML

**不做什么（明确砍掉，避免失控）**

- 多用户注册、评论、点赞、图片上传、富文本编辑器、全文搜索、后台管理前端框架

**完成定义（一句话验收）**

> 打开浏览器 → 登录 → 写一篇 Markdown → 发布 → 首页能看到它 → 点进去排版正常 → 草稿不出现。

---

## 2. 技术选型

| 层 | 选择 | 理由 |
| --- | --- | --- |
| Web 框架 | Gin | 练习目标 |
| 路由风格 | 服务端渲染（`html/template`） | 博客本质是文档站，SSR 最快形成闭环，能练到 `c.HTML`、模板布局、表单绑定；比"API + 前端框架"少一半工作量 |
| ORM | GORM + SQLite | 已有依赖，零运维 |
| 配置 | viper | 已有 |
| Markdown | `github.com/yuin/goldmark` | 纯 Go、无 cgo、社区标准 |
| 密码 | `golang.org/x/crypto/bcrypt` | 不存明文 |
| 会话 | `github.com/gin-contrib/sessions`（cookie store） | 顺手练中间件 |

> 备选：如果你更想练 API，把 `c.HTML` 全换成 `c.JSON`，模板层删掉，其余阶段不变。**建议先按本文档做 SSR 版**，做完再考虑加一层 `/api/v1`。

---

## 3. 目录结构（目标形态）

起步阶段可以更扁平，阶段 6 再重构到这个样子。

```
blog/
├── main.go                 # 入口：装配依赖、启动、优雅关闭
├── config/
│   ├── config.go           # viper
│   ├── config.yaml
│   └── db.go               # gorm 连接（可加 AutoMigrate）
├── internal/               # internal/ 下的包外部模块无法 import
│   ├── model/
│   │   └── post.go         # Post、User 结构体 + 状态常量
│   ├── repository/         # 只碰数据库
│   │   └── post_repo.go
│   ├── service/            # 业务规则：slug、发布、分页计算
│   │   └── post_service.go
│   ├── handler/            # 只碰 HTTP：绑定、校验、渲染
│   │   ├── page_handler.go
│   │   ├── admin_handler.go
│   │   └── auth_handler.go
│   ├── middleware/
│   │   └── auth.go
│   └── router/
│       └── router.go       # 路由表集中在这里
├── templates/
│   ├── layout/base.html
│   ├── page/index.html
│   ├── page/post.html
│   ├── page/about.html
│   └── admin/{login,list,edit}.html
├── static/style.css
└── plan.md
```

⚠️ 现有代码是 `blog/config` 这种根目录包，不算错。要么保持根目录包、把 `internal/` 只用于新代码；要么阶段 6 统一挪进 `internal/`。别一半一半。

---

## 4. 阶段计划

每个阶段都给了**验收标准**，不达标不要进下一阶段。

### M0 · 骨架跑起来（0.5 天）

**做**

1. `go get github.com/gin-gonic/gin`
2. 修上面 3 个坑，`InitDB` 后 `AutoMigrate` 空表也行
3. `main.go` 起一个 `gin.Default()`，注册 `GET /healthz` 返回 `{"status":"ok"}`
4. 用 `AppConfig.App.Port` 启动（注意 yaml 里已经是 `:3000`，别拼成 `::3000`）
5. 优雅关闭：`http.Server` + `signal.NotifyContext` + `srv.Shutdown(ctx)`

**Gin 知识点**：`gin.Default()` vs `gin.New()`、`r.Run()`、路由注册。

**验收**：`go run .` 后 `curl localhost:3000/healthz` 返回 200；`Ctrl+C` 时打印 "shutting down" 并正常退出。

---

### M1 · 数据模型与迁移（0.5 天）

**结构体**

```go
type Post struct {
    ID          uint       `gorm:"primaryKey"`
    Title       string     `gorm:"size:200;not null"`
    Slug        string     `gorm:"size:200;uniqueIndex;not null"` // URL 用
    Summary     string     `gorm:"size:500"`
    Content     string     `gorm:"type:text"`                     // Markdown 原文
    Status      string     `gorm:"size:20;index;not null;default:draft"` // draft | published
    Tags        string     `gorm:"size:200"`                      // "go,gin"，够用
    PublishedAt *time.Time
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

**任务**

- `AutoMigrate(&Post{}, &User{})`
- 写一个 `seed` 入口（`go run . -seed` 或 `cmd/seed`）插入 3 篇假文章 —— 有数据你才能做 M2 的页面
- 明确 slug 规则：英文标题转 kebab-case；中文标题可直接保留中文（URL 会编码）或退化成 `post-<id>`

**验收**：`sqlite3 blog.db ".schema posts"` 能看到表；`SELECT * FROM posts` 有 3 条。

---

### M2 · 只读页面（1 天）—— 第一个可展示成果

**任务**

1. `r.LoadHTMLGlob("templates/**/*.html")`、`r.Static("/static", "./static")`
2. 用 `{{ define "base" }}` + `{{ template "base" . }}` 做布局（侧边栏 / 页头 / 页脚）
3. 首页：分页列表（`page`、`page_size` 从 `c.DefaultQuery` 取，GORM `Limit/Offset` + `Count`），只查 `status = published`
4. 详情页：`c.Param("id")`（先按 ID，URL 稳定了再加 slug）→ 查不到返回 404 页
5. Markdown 渲染：goldmark 把 `Content` 转 HTML，用 `template.HTML` 输出
6. 写点 CSS（20 行以内，能看就行）
7. 列表用 `Preload`/单表查询时注意 N+1（博客量小无所谓，但要知道）

**Gin 知识点**：`c.HTML`、`c.Param`、`c.Query`、`c.DefaultQuery`、`r.Static`、`gin.H`。

**验收**：浏览器打开 `/` 看到 3 篇；点进去排版正确；访问 `/posts/9999` 返回 404 页面而不是 panic。

---

### M3 · 写操作 CRUD（1 天）

**路由**（`admin` 组）

```go
admin := r.Group("/admin", middleware.AuthRequired())
{
    admin.GET("/posts", h.List)
    admin.GET("/posts/new", h.NewForm)
    admin.POST("/posts", h.Create)
    admin.GET("/posts/:id/edit", h.EditForm)
    admin.POST("/posts/:id", h.Update)
    admin.POST("/posts/:id/delete", h.Delete)
}
```

**任务**

1. 表单结构体 + `c.ShouldBind(&form)`，用 `binding:"required,max=200"` 做校验，返回 422 时把错误渲染回表单（**别丢用户输入**）
2. 校验失败 → 重新渲染表单并带上错误信息；成功 → `c.Redirect(302, "/admin/posts")`（**PRG 模式**，防止刷新重复提交）
3. 删除用 POST + 表单（不要用 GET，浏览器预取会误删）
4. 删除/创建后给个提示（session flash，或简单 query 参数 `?ok=1`）
5. `status` 用 `<select>`，绑定成 string 或自定义类型

**Gin 知识点**：`c.ShouldBind`、`binding` tag、`c.Redirect`、`c.Status`、表单 `form` tag。

**验收**：不登录能进 `/admin/posts`？→ 此时还没有认证，先记着，M4 补上。能新建、编辑、删除，校验为空时页面保留已填内容。

---

### M4 · 认证与中间件（0.5–1 天）

**任务**

1. `User{ID, Username uniqueIndex, PasswordHash, CreatedAt}`，用 `bcrypt.GenerateFromPassword` 存哈希
2. 登录页 `GET/POST /admin/login`，`POST /admin/logout`
3. session：`gin-contrib/sessions` + cookie store，登录成功 `c.Set("uid", user.ID)`（session 里）
4. `AuthRequired()` 中间件：`c.Get("uid")` 为空 → `c.Redirect(302, "/admin/login")` 并 `c.Abort()`
5. 初始化管理员：首次启动时若表为空，用环境变量或 `-init-admin` 参数创建（别把密码写进 yaml 提交到 git）

**Gin 知识点**：`c.Next()`、`c.Abort()`、`c.Set/c.Get`（这是 Gin 里跨中间件传值的标准方式）、`c.MustGet`。

**验收**：未登录访问 `/admin/posts` 跳登录页；登录后能进；登出后再访问又跳回登录页；直接改 cookie 值伪造不了（签名）。

---

### M5 · 草稿、标签、细节（0.5 天）

- 草稿只在 `/admin` 可见，公开页强制过滤 `status = 'published'`（**两处都要过滤，别只在前端隐藏**）
- 设置 `PublishedAt`：第一次从 draft → published 时写入，改动不覆盖
- 按标签筛选 `/tags/:tag`，用 `WHERE tags LIKE ?`（练习够用；数据量大了再拆 `post_tags` 关联表）
- 空状态：没文章时首页显示一句"还没有文章"
- 表单里加删除确认（`onsubmit="return confirm('确定删除？')"`）

---

### M6 · 工程化与重构（1 天）

1. **分层重构**：handler 里直接写 GORM 的地方抽成 `repository` + `service`（这一层是为练习"接口 + 依赖注入"，别为了分层而分层，一个接口一个实现就够）
2. **错误处理统一**：handler 里 `c.Error(err)`，注册 `r.Use(gin.CustomRecovery(...))` 或自定义中间件统一转 500 页；业务错误用自定义 `AppError` 带状态码
3. **日志**：`log/slog` 结构化日志；`gin.LoggerWithFormatter` 或自己写一个请求日志中间件（记录 method、path、status、耗时、request id）
4. **资源嵌入**：`//go:embed templates static` + `template.ParseFS`，让二进制可以脱离源码目录运行（**这是部署时最常见的坑**）
5. **配置分环境**：`-config ./config/config.yaml` 用 flag 指定；敏感信息走环境变量覆盖（viper `AutomaticEnv` + `SetEnvPrefix`）
6. `Makefile`：`run` / `test` / `build` / `fmt`
7. `go vet ./...`、`gofmt -l .` 全部干净

---

### M7 · 测试与部署（1 天）

**测试**

- handler 用 `httptest` + `gin.New()`（不用 `gin.Default()`，避免日志噪音），断言状态码和关键 HTML 片段
- repository/service 用 SQLite 内存库：`file::memory:?cache=shared`，且 `SetMaxOpenConns(1)`（否则不同连接看到不同内存库，这个坑会耗你一小时）
- 至少覆盖：首页 200、详情 404、未登录 302、创建成功后能查到

**部署**

- 编译：`CGO_ENABLED=1 go build -ldflags="-s -w" -o blog .`（SQLite 驱动 `mattn/go-sqlite3` 依赖 cgo；想彻底摆脱 cgo 可换 `github.com/glebarez/sqlite`）
- SQLite 文件放挂载卷，别放在镜像层
- 反代：Caddy/Nginx → `127.0.0.1:3000`，`GIN_MODE=release`
- 备份：`sqlite3 blog.db ".backup backup.db"` 定时执行

---

## 5. 路由总表

| 方法 | 路径 | 说明 | 保护 |
| --- | --- | --- | --- |
| GET | `/` | 首页列表（分页） | 公开 |
| GET | `/posts/:id` | 文章详情 | 公开 |
| GET | `/tags/:tag` | 标签筛选 | 公开 |
| GET | `/about` | 关于页 | 公开 |
| GET | `/healthz` | 健康检查 | 公开 |
| GET/POST | `/admin/login` | 登录 | 公开 |
| POST | `/admin/logout` | 登出 | 需登录 |
| GET | `/admin/posts` | 后台列表（含草稿） | 需登录 |
| GET | `/admin/posts/new` | 新建表单 | 需登录 |
| POST | `/admin/posts` | 创建 | 需登录 |
| GET | `/admin/posts/:id/edit` | 编辑表单 | 需登录 |
| POST | `/admin/posts/:id` | 更新 | 需登录 |
| POST | `/admin/posts/:id/delete` | 删除 | 需登录 |

⚠️ Gin 的路由树对冲突很敏感：`/posts/:id` 和 `/posts/new` 这种同层静态/通配冲突会在启动时 panic。上表已避开；后续加路由前先想清楚层级。

---

## 6. Gin 知识地图（对照阶段）

| 知识点 | 在哪一阶段练到 |
| --- | --- |
| `gin.Default` / `gin.New` / `Run` | M0 |
| 路由组 `Group` + 组级中间件 | M3 / M4 |
| `c.Param` / `c.Query` / `c.DefaultQuery` | M2 |
| `c.ShouldBind` + `binding` 校验 | M3 |
| `c.HTML` / `LoadHTMLGlob` / 布局模板 | M2 |
| `r.Static` 静态资源 | M2 |
| `c.Redirect` / `c.Status` / `c.JSON` | M0 / M3 |
| 中间件 `Next` / `Abort` / `Set` / `Get` | M4 |
| `c.Error` + 统一错误处理 | M6 |
| 优雅关闭 | M0 |
| `httptest` 测试 | M7 |

---

## 7. 依赖安装清单

```bash
go get github.com/gin-gonic/gin
go get github.com/yuin/goldmark
go get golang.org/x/crypto/bcrypt
go get github.com/gin-contrib/sessions          # 可选，用 signed cookie 也行
go mod tidy
```

---

## 8. 已知坑（提前看，能省几小时）

1. **模板路径相对 cwd**：`go run .` 没问题，但 `./blog` 从别的目录启动就 404 → M6 用 `embed.FS` 解决。
2. **SQLite 并发写**：报 `database is locked` → DSN 加 `_busy_timeout=5000`，或 `sqlDB.SetMaxOpenConns(1)`。
3. **内存库测试串数据**：`:memory:` 每个连接一个独立库，必须 `file::memory:?cache=shared` + 单连接。
4. **`AutoMigrate` 只加不删**：改字段类型/删字段不会自动处理，练习期直接删 `blog.db` 重建。
5. **`template.HTML` 是 XSS 口子**：只对"goldmark 渲染后的结果"用；用户输入（标题、标签、摘要）必须走默认转义。
6. **`gin.Default()` 自带 Logger + Recovery**：测试里用它会产生一堆日志，也可能把 panic 吞成 500 让你以为"没问题"。
7. **端口重复拼接**：yaml 里已是 `:3000`，代码里别写 `":" + port`。
8. **viper 路径**：`AddConfigPath("./config")` 依赖启动目录，部署时会挂 → M6 改 flag。
9. **`c.ShouldBind` 的坑**：它会把已绑定的字段覆盖成零值，校验失败重渲染表单时要自己保留用户输入（把 `form` 传回模板）。
10. **CSRF**：本计划没做（单用户自用可接受）。如果博客要公开部署到公网，至少给表单加同源检查或 token，这是已知缺口。

---

## 9. 时间表（每天 2–3 小时）

| 天 | 内容 | 产出 |
| --- | --- | --- |
| D1 | M0 + 修坑 + git init | `curl /healthz` 通 |
| D2 | M1 模型 + 种子数据 | 表建好，有 3 条数据 |
| D3 | M2 列表 + 详情 + 模板 | 浏览器能看博客 |
| D4 | M3 后台 CRUD | 能写文章 |
| D5 | M4 登录 + 中间件 | 后台有门禁 |
| D6 | M5 + M6 重构 | 分层、统一错误、embed |
| D7 | M7 测试 + 部署 | 线上可访问 |

> 如果只有周末两天：只做 D1–D5，砍掉 M6/M7，先拿到"能写能看"的成就感。

---

## 10. 每阶段自检（Definition of Done）

- [ ] `go build ./...` 无错误，`go vet ./...` 无告警
- [ ] 手动走一遍该阶段所有新增路由（含 404 / 校验失败 / 未登录路径）
- [ ] `git commit` 信息说清做了什么
- [ ] 有新增依赖就 `go mod tidy`

---

## 11. 做完之后的扩展方向（挑一个深入）

1. **RSS / sitemap.xml** —— 练 `c.XML`、`xml` tag
2. **评论** —— 练关联查询、分页、审核状态
3. **全文搜索** —— SQLite FTS5，练原生 SQL
4. **图片上传** —— `c.FormFile`、`SaveUploadedFile`、大小/类型校验
5. **拆 API + 前端** —— 保留 handler 逻辑，输出 `c.JSON`，前端用 Vite/React；对比 SSR 的取舍
6. **Docker + GitHub Actions** —— 多阶段构建、cgo 编译、自动发版
7. **多用户 + 权限** —— 角色表、中间件分级（`AuthRequired("admin")`）

---

## 12. 第一个 30 分钟（现在就做）

```bash
git init
go get github.com/gin-gonic/gin

# 改 config/config.yaml 的 dsn 为 sqlite
# 改 config/db.go，加 var DB *gorm.DB 并在 Open 后赋值
# main.go 里：InitConfig -> InitDB -> gin.Default() -> GET /healthz -> Run(AppConfig.App.Port)

go run .
curl -i localhost:3000/healthz
```

跑通那一刻再往下走，比先设计三天目录结构有用得多。
