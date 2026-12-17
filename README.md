# 随记

一个只有自己看的个人博客。全站（含附件）都需要登录，首页是三列卡片流，编辑器支持富文本与 Markdown 两种独立内容。

## 技术栈

- 后端：Go 1.25 + Gin + pgx，自写轻量迁移器（启动时自动执行）
- 前端：Vue 3 + TypeScript + Vite + Naive UI + Tailwind CSS 4
- 数据库：PostgreSQL（外部实例，通过 .env 连接）
- 部署：单个 Docker 镜像，Go 托管编译后的前端与 API

## 功能

- 登录 / 登出，无注册入口；首次启动自动创建 admin，网页可修改显示名称
- 首页卡片流：3 列瀑布流、渐进加载、有图取首图、无图用标题封面
- 分类、标签、搜索（标题 + 摘要）、草稿箱
- 文章详情：GFM 表格、任务列表、代码块、KaTeX 公式、白名单 iframe
- 编辑器：富文本（TipTap）与 Markdown 两份内容独立保存，用「展示格式」决定公开页用哪一份
- 附件上传：本地卷、类型白名单（扩展名 + 真实内容双重校验）、分类型大小上限，访问同样需要登录
- 音视频附件：在编辑器中上传后以原生播放器插入，富文本预览、Markdown 预览与发布页都可以直接播放和拖动进度

## 目录

~~~
cmd/server        后端入口
cmd/user          创建/重置用户
internal/config   环境变量
internal/db       连接池与迁移
internal/auth     管理员初始化、登录、会话与账号设置
internal/posts    文章、分类、标签、搜索、预览
internal/uploads  附件上传（白名单校验）与受保护的静态访问
migrations        SQL 迁移（embed）
web               Vue 前端
design            设计稿与说明
~~~

## 本地开发

1. 准备 .env（参考 .env.example），至少填好 DB_HOST / DB_USER / DB_NAME / DB_PASSWORD / DB_SCHEMA。
2. 启动后端（读 .env，默认 16890）：

~~~
go run ./cmd/server
~~~

数据库中不存在 `admin` 时，启动流程会自动创建该账号，并在控制台打印一次包含字母、数字和标点的 20 位随机初始密码。已有 `admin` 时不会修改账号，也不会重复打印密码。

3. 启动前端（5173，/api 与 /uploads 代理到 16890）：

~~~
cd web && npm install && npm run dev
~~~

打开 http://127.0.0.1:5173，使用初始账号和密码登录。登录后点击页头的显示名称可打开账号设置并修改名称；没有注册入口。

如需通过 CLI 重置密码：

~~~
go run ./cmd/user -u admin -p '你的新密码'
~~~

## 构建与部署

~~~
cd web && npm run build       # 产物 web/dist
go build ./...                # 或直接 docker build
~~~

单镜像部署（数据库不在镜像内）：

~~~
docker build -t any-blog .
docker run -d --name any-blog \
  --env-file .env \
  -p 16890:16890 \
  -v any-blog-data:/app/data \
  any-blog
~~~

- Go 在生产镜像里同时托管 web/dist 与 /api，SPA 路由回落 index.html
- /app/data 保存上传的附件，务必挂卷
- 走 HTTPS 反代时把 COOKIE_SECURE 设为 true
- 健康检查：GET /api/health

## 环境变量

| 变量 | 说明 | 默认 |
| --- | --- | --- |
| APP_PORT | 监听端口 | 16890 |
| DB_HOST / DB_PORT / DB_USER / DB_PASSWORD / DB_NAME | PostgreSQL 连接 | — |
| DB_SCHEMA | 业务 schema，启动时自动创建 | public |
| DB_SSLMODE | 数据库 SSL 模式 | disable |
| UPLOAD_DIR | 附件存放目录 | data/uploads |
| UPLOAD_ALLOWED_EXTS | 可选，从内置白名单中收窄允许的扩展名（逗号分隔，如 `jpg,png,mp3,mp4,pdf`） | 空（使用全部内置类型） |
| COOKIE_SECURE | 仅 HTTPS 下发送会话 cookie | false |
| SESSION_DAYS | 会话有效期（天） | 7 |

## 数据与接口

- 迁移在启动时自动执行，表建在 DB_SCHEMA 下；分类会种子写入四个。
- 主要接口（除登录与健康检查外都需要登录）：
  - POST /api/auth/login、POST /api/auth/logout、GET/PATCH /api/auth/me
  - GET/POST /api/posts、GET /api/posts/:slug、PUT/DELETE /api/posts/:id
  - GET /api/categories、GET /api/tags、POST /api/preview
  - POST /api/uploads（返回 url / mime / kind / name / size）、GET /uploads/*（受保护，支持 Range）
- 列表使用游标分页（cursor + limit），默认 6 条。

## 附件上传

- 内置白名单：图片 `jpg / png / webp / gif`，音频 `mp3 / m4a / wav / ogg / flac / aac`，视频 `mp4 / webm / mov`，文档 `pdf / txt / md / doc / docx / xls / xlsx / ppt / pptx / zip`
- 扩展名必须在白名单内，同时用文件头嗅探真实类型，伪装扩展名会被拒绝
- 大小上限：图片 10MB，音频 / 视频 200MB，文档 50MB
- 需要收窄类型时设置 `UPLOAD_ALLOWED_EXTS`（只能从内置白名单里选，写错会在启动时报错）
- 前端按返回的 `kind` 插入：图片用图片节点，音视频用原生 `audio` / `video` 播放器，其他附件用链接
- 能否播放取决于浏览器对编码的支持（推荐 MP4/H.264 + AAC、WebM、MP3）

## 编辑器约定

富文本与 Markdown 是两份独立内容，切换只换视图，不会互相转换。发布时以「展示格式」为准：

- 展示格式 = 富文本：公开页使用 content_html
- 展示格式 = Markdown：公开页在读取时渲染 content_md

因此只编辑一边时，另一边会过时；发布前请确认展示格式对应的内容不为空。

## 已知限制

- 只支持单用户，没有注册与找回密码
- 搜索为 ILIKE 简单匹配，够个人博客使用
- 附件存本地卷，未接对象存储
- 音视频是否可播放取决于浏览器对编码的支持
- 公式在阅读端用 KaTeX 渲染，编辑器内以 $...$ 文本形式保留

## 设计稿

design/homepage.html 是主页设计稿，design/spec.html 是说明文档，可作为样式参考。
