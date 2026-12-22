随记：一个只有自己看的个人博客。后端 Go 1.26.12 + Gin + pgx，前端 Vue 3 + TypeScript + Vite（Naive UI、Tailwind CSS 4、TipTap），PostgreSQL 为外部实例；生产为单 Docker 镜像，Go 同时托管 `web/dist` 与 API。全站（含图片）都需要登录。

## Setup commands

- 安装依赖：`go mod download` 与 `cd web && npm ci`（本地开发可用 `npm install`；CI 与镜像使用 Node 22）
- 准备配置：复制 `.env.example` 为 `.env`，至少填写 `DB_HOST` / `DB_USER` / `DB_NAME` / `DB_PASSWORD` / `DB_SCHEMA`；本地 http 开发需把 `COOKIE_SECURE` 改为 `false`，本地数据库未启用 TLS 时把 `DB_SSLMODE` 改为 `disable`（生产保持 `true` / `require`）
- 启动后端：`go run ./cmd/server`（读 `.env`，默认监听 :16890；启动时自动执行迁移，无 `admin` 时自动创建并打印初始密码）
- 启动前端：`cd web && npm run dev`（:5173，`/api` 与 `/uploads` 代理到 :16890）
- 构建前端：`cd web && npm run build`（即 `vue-tsc -b && vite build`，产物 `web/dist`）
- 构建后端：`go build ./...`
- 类型检查：`cd web && npx vue-tsc -b`（`npm run build` 已包含）
- 测试：`go test ./...`；Go 静态检查：`go vet ./...`；漏洞扫描：`go run golang.org/x/vuln/cmd/govulncheck@latest ./...`
- 静态检查：仓库未配置 golangci-lint / ESLint / Prettier；Go 用 `gofmt -w` 保持格式，前端依靠 `vue-tsc` 类型检查

## Project layout

- `cmd/server/` — 后端入口（仅调用 `internal/app.Run`）
- `internal/app/` — 启动装配（配置、数据库、迁移、管理员初始化、HTTP 服务、定时维护与优雅退出）
- `internal/api/` — Gin 服务组装（`Deps` / `Server`）与全部路由注册
- `internal/entity/` — 领域模型、校验与统一错误（`APIError`）；`internal/mapper/` — 实体到 JSON 接口契约的转换
- `internal/service/{auth,posts,uploads}/` — 业务用例、持久化端口（ports）与 pgx store；附件白名单与孤立清理
- `internal/handler/{auth,posts,uploads,system,httputil}/` — HTTP 参数绑定、错误映射、健康检查、上传访问与静态资源托管
- `internal/middleware/` — 鉴权（`RequireAuth`）、安全响应头、Origin 校验、请求体上限与限流
- `internal/content/` — Markdown 渲染与 HTML 清洗（Goldmark + bluemonday，iframe 注入 sandbox、链接补 rel）
- `internal/config/` — 环境变量加载；`internal/db/` — pgx 连接池与迁移器
- `migrations/` — embed 的 SQL 迁移，按文件名顺序执行并记录到 `schema_migrations`
- `web/` — Vue 前端（`src/views` 页面、`src/components` 组件、`src/api` 请求与类型、`src/stores` Pinia 状态、`src/styles` 全局样式）
- `deploy/` — 反向代理示例配置
- `design/` — 主页设计稿与说明（样式参考）

## Code style

- Go：标准 `gofmt` 格式；注释与面向用户的错误文案用中文
- 后端分层：`handler`（HTTP 绑定/响应）→ `service`（业务用例，经 ports 依赖 `store`）→ `entity` / `mapper`；中间件在 `internal/middleware`，路由集中在 `internal/api/routes.go`，生命周期装配在 `internal/app`
- 接口方法只用 `GET` / `POST`，不使用 `PUT` / `PATCH` / `DELETE`；文章更新用 `POST /api/posts/:id`，删除用 `POST /api/posts/:id/delete`
- 前端：Vue SFC 使用 `<script setup lang="ts">`；TypeScript 开启 `noUnusedLocals` / `noUnusedParameters`
- 前端未配置格式化工具，沿用现有风格：2 空格缩进、单引号、无分号、尾随逗号（见 `web/src/api/client.ts`）
- 接口请求统一走 `web/src/api/client.ts` 的 axios 实例（`baseURL: '/api'`，携带 cookie）；401 时派发 `auth:unauthorized` 事件（`GET /auth/me` 登录态探测除外，其 401 由 `fetchMe` 与路由守卫统一跳转，避免覆盖 redirect）

## Testing instructions

- Go 单元测试：`go test ./...`（标准 `testing` 包，参考 `internal/entity/user_test.go`、`internal/middleware/security_test.go`、`internal/service/posts/service_test.go`）
- 前端暂无测试框架与测试脚本；改动至少保证 `cd web && npm run build` 通过
- CI（`.github/workflows/ci.yml`）在 push 到 `main` 与 PR 时运行：`go test ./...`、`go vet ./...`、`govulncheck ./...`、`go build ./...`、前端 `npm ci`、`npm audit --omit=dev` 与 `npm run build`
- 新增后端行为请补充对应包的 `*_test.go`

## PR & commit conventions

- 默认分支为 `main`；在功能分支开发并通过 PR 合并，不要直接提交到 `main`
- 提交信息使用 Conventional Commits（`feat:` / `fix:` / `ci:` / `chore:`，描述可用中文）
- CI 全绿后可用 `gh pr create` 开 PR

## Security & domain notes

- 绝不提交密钥：`.env` 已在 `.gitignore` 中，只提交 `.env.example`
- 除 `POST /api/auth/login` 与 `GET /api/health` 外，所有接口及 `/uploads/*` 都要求登录；无注册入口，单用户
- 改密只在登录后的网页 / 接口完成（`POST /api/auth/password`），不提供 CLI 改密；改密会撤销该用户全部旧会话并换发当前设备会话
- 会话最长保留 `SESSION_DAYS` 天，连续 24 小时无请求自动失效；过期会话由后台维护任务定时清理
- 首次启动自动创建 admin 并在控制台打印一次随机初始密码（刻意保留该行为）
- Markdown 渲染结果经 bluemonday 清洗，iframe 走白名单并统一注入 sandbox；文档类附件以 attachment 下载
- 安全中间件：CSP 等响应头、写请求 Origin 校验、JSON 请求体上限、登录 / 健康检查限流（`TRUSTED_PROXIES` 需按反代来源配置）；Cookie 在 `COOKIE_SECURE=true` 时使用 `__Host-` 前缀
- 上传限制按类型区分（图片 10MB、音视频 200MB、文档 50MB）并校验真实 MIME；`txt/md` 仅接受纯文本 / Markdown
- 新增表结构请添加新的编号 SQL 文件到 `migrations/`，不要修改已执行过的 `0001_init.sql`
- 编辑器约定：富文本与 Markdown 是两份独立内容，互不转换；公开页用哪份由文章「展示格式」决定
- HTTPS 反代部署时设置 `COOKIE_SECURE=true`，容器端口只绑定回环；上传目录 `/app/data` 需挂卷
