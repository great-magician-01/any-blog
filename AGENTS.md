# AGENTS.md

随记：一个只有自己看的个人博客。后端 Go 1.25 + Gin + pgx，前端 Vue 3 + TypeScript + Vite（Naive UI、Tailwind CSS 4、TipTap），PostgreSQL 为外部实例；生产为单 Docker 镜像，Go 同时托管 `web/dist` 与 API。全站（含图片）都需要登录。

## Setup commands

- 安装依赖：`go mod download` 与 `cd web && npm ci`（本地开发可用 `npm install`；CI 与镜像使用 Node 22）
- 准备配置：复制 `.env.example` 为 `.env`，至少填写 `DB_HOST` / `DB_USER` / `DB_NAME` / `DB_PASSWORD` / `DB_SCHEMA`
- 启动后端：`go run ./cmd/server`（读 `.env`，默认监听 :16890；启动时自动执行迁移，无 `admin` 时自动创建并打印初始密码）
- 启动前端：`cd web && npm run dev`（:5173，`/api` 与 `/uploads` 代理到 :16890）
- 构建前端：`cd web && npm run build`（即 `vue-tsc -b && vite build`，产物 `web/dist`）
- 构建后端：`go build ./...`
- 类型检查：`cd web && npx vue-tsc -b`（`npm run build` 已包含）
- 测试：`go test ./...`
- 静态检查：仓库未配置 golangci-lint / ESLint / Prettier；Go 用 `gofmt -w` 保持格式，前端依靠 `vue-tsc` 类型检查

## Project layout

- `cmd/server/` — 后端入口（配置加载、迁移、管理员初始化、HTTP 服务与优雅退出）
- `cmd/user/` — 命令行创建/重置用户：`go run ./cmd/user -u admin -p '新密码'`
- `internal/httpapi/` — Gin 路由组装与前端静态资源托管
- `internal/auth/` — 管理员初始化、登录、会话 cookie、账号设置
- `internal/posts/` — 文章、分类、标签、搜索、预览（handler / repo / types）
- `internal/content/` — Markdown 渲染与 HTML 清洗（Goldmark + bluemonday）
- `internal/uploads/` — 图片上传与受保护的静态访问
- `internal/config/` — 环境变量加载；`internal/db/` — pgx 连接池与迁移器
- `migrations/` — embed 的 SQL 迁移，按文件名顺序执行并记录到 `schema_migrations`
- `web/` — Vue 前端（`src/views` 页面、`src/components` 组件、`src/api` 请求与类型、`src/stores` Pinia 状态、`src/styles` 全局样式）
- `design/` — 主页设计稿与说明（样式参考）

## Code style

- Go：标准 `gofmt` 格式；注释与面向用户的错误文案用中文
- 后端按领域包组织（`auth` / `posts` / `uploads` 各含 handler、repo、types），路由集中在 `internal/httpapi/router.go`
- 前端：Vue SFC 使用 `<script setup lang="ts">`；TypeScript 开启 `noUnusedLocals` / `noUnusedParameters`
- 前端未配置格式化工具，沿用现有风格：2 空格缩进、单引号、无分号、尾随逗号（见 `web/src/api/client.ts`）
- 接口请求统一走 `web/src/api/client.ts` 的 axios 实例（`baseURL: '/api'`，携带 cookie）；401 时派发 `auth:unauthorized` 事件

## Testing instructions

- Go 单元测试：`go test ./...`（标准 `testing` 包，参考 `internal/auth/bootstrap_test.go`）
- 前端暂无测试框架与测试脚本；改动至少保证 `cd web && npm run build` 通过
- CI（`.github/workflows/ci.yml`）在 push 到 `main` 与 PR 时运行：`go test ./...`、`go build ./...`、前端 `npm ci && npm run build`
- 新增后端行为请补充对应包的 `*_test.go`

## PR & commit conventions

- 默认分支为 `main`；在功能分支开发并通过 PR 合并，不要直接提交到 `main`
- 提交信息使用 Conventional Commits（`feat:` / `fix:` / `ci:` / `chore:`，描述可用中文）
- CI 全绿后可用 `gh pr create` 开 PR

## Security & domain notes

- 绝不提交密钥：`.env` 已在 `.gitignore` 中，只提交 `.env.example`
- 除 `POST /api/auth/login` 与 `GET /api/health` 外，所有接口及 `/uploads/*` 都要求登录；无注册入口，单用户
- Markdown 渲染结果经 bluemonday 清洗，iframe 走白名单；上传限制 10MB 并校验 MIME 类型白名单
- 新增表结构请添加新的编号 SQL 文件到 `migrations/`，不要修改已执行过的 `0001_init.sql`
- 编辑器约定：富文本与 Markdown 是两份独立内容，互不转换；公开页用哪份由文章「展示格式」决定
- HTTPS 反代部署时设置 `COOKIE_SECURE=true`；上传目录 `/app/data` 需挂卷
