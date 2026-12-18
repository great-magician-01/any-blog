# 随记

一个只有自己看的个人博客。全站（含附件）都需要登录，首页是三列卡片流，编辑器支持富文本与 Markdown 两种独立内容。

## 技术栈

- 后端：Go 1.26.12 + Gin + pgx，自写轻量迁移器（启动时自动执行）
- 前端：Vue 3 + TypeScript + Vite + Naive UI + Tailwind CSS 4
- 数据库：PostgreSQL（外部实例，通过 .env 连接）
- 部署：单个 Docker 镜像，Go 托管编译后的前端与 API

## 功能

- 登录 / 登出，无注册入口；首次启动自动创建 admin，并在控制台打印一次包含字母、数字和标点的 20 位随机初始密码
- 登录后可在页头「账号设置」中修改显示名称和密码；改密会校验当前密码，撤销该账号的全部旧会话并重新签发当前设备的会话
- 首页卡片流：3 列瀑布流、渐进加载、有图取首图、无图用标题封面
- 分类、标签、搜索（标题 + 摘要）、草稿箱
- 文章详情：GFM 表格、任务列表、代码块、KaTeX 公式、白名单 iframe（统一注入 sandbox）
- 编辑器：富文本（TipTap）与 Markdown 两份内容独立保存，用「展示格式」决定公开页用哪一份
- 附件上传：本地卷、类型白名单（扩展名 + 真实内容双重校验）、分类型大小上限，访问同样需要登录
- 音视频附件：在编辑器中上传后以原生播放器插入，富文本预览、Markdown 预览与发布页都可以直接播放和拖动进度
- 安全基础：CSP 等安全响应头、写请求 Origin 校验、登录与健康检查限流、JSON 请求体上限、会话过期清理、孤立附件清理

## 目录

~~~
cmd/server              后端入口（调用 internal/app）
internal/app            启动装配：配置、迁移、管理员初始化、维护任务与优雅退出
internal/api            Gin 服务组装与路由注册
internal/config         环境变量
internal/db             连接池与迁移
internal/entity         领域模型、校验与统一错误
internal/mapper         实体到 JSON 接口契约的转换
internal/middleware     鉴权、安全响应头、Origin 校验、限流与请求体上限
internal/service        业务用例、持久化端口与 pgx store（auth / posts / uploads）
internal/handler        HTTP 绑定、错误映射、健康检查与静态资源（auth / posts / uploads / system / httputil）
internal/content        Markdown 渲染与 HTML 清洗
migrations        SQL 迁移（embed）
web               Vue 前端
deploy            反向代理示例配置
design            设计稿与说明
~~~

## 本地开发

1. 准备 `.env`（参考 `.env.example`），至少填好 `DB_HOST` / `DB_USER` / `DB_NAME` / `DB_PASSWORD` / `DB_SCHEMA`。
   本地是 http 开发（`http://127.0.0.1:5173`），需要把 `.env` 里的 `COOKIE_SECURE` 改为 `false`；如果本地 PostgreSQL 未启用 TLS，把 `DB_SSLMODE` 改为 `disable`（启动时会打印警告，生产环境不要这样设置）。
2. 启动后端（读 `.env`，默认 16890）：

~~~
go run ./cmd/server
~~~

   首次启动会自动创建 `admin`，并在控制台打印一次 20 位随机初始密码；已有 `admin` 时不会修改账号，也不会重复打印。

3. 启动前端（5173，`/api` 与 `/uploads` 代理到 16890）：

~~~
cd web && npm install && npm run dev
~~~

打开 http://127.0.0.1:5173 登录。登录后点击页头的显示名称打开账号设置，可修改显示名称或密码；没有注册入口，改密只能在网页完成。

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
  -p 127.0.0.1:16890:16890 \
  --read-only --tmpfs /tmp:rw,size=512m \
  --cap-drop ALL --security-opt no-new-privileges:true \
  --log-driver json-file --log-opt max-size=10m --log-opt max-file=3 \
  -v any-blog-data:/app/data \
  any-blog
~~~

公网部署要点：

- 应用只提供 HTTP，**不要直接对公网暴露 16890**；示例把端口绑定在 `127.0.0.1`，由 HTTPS 反向代理（Nginx / Caddy 等）对外提供 TLS。可参考 `deploy/nginx.conf.example`。
- `.env` 中 `COOKIE_SECURE=true`（同时启用 Secure Cookie 与 HSTS）、`DB_SSLMODE=require` 或 `verify-full`；本地开发才用 `false` / `disable`。
- 反代与容器不在同一网络时，设置 `TRUSTED_PROXIES` 为反代来源 IP/CIDR，应用才能从 `X-Forwarded-For` 取到真实客户端 IP 做限流；不设置时一律按直连地址计算，且不信任伪造的转发头。
- 反代需保留 Host 头；如果改写了 Host，设置 `ALLOWED_ORIGINS=https://你的域名`。
- 数据库不要公网暴露，应用数据库账号只授权业务 schema 所需权限。
- 首次启动的初始密码会按约定打印一次到容器日志；拿到后请尽快在账号设置中改密，并限制日志访问、配置日志轮转。
- `/app/data` 保存上传的附件，务必挂卷；`--read-only` 下 `/tmp` 供上传临时文件使用。
- 健康检查：`GET /api/health`（结果缓存 5 秒）。

## 环境变量

| 变量 | 说明 | 默认 |
| --- | --- | --- |
| APP_PORT | 监听端口 | 16890 |
| DB_HOST / DB_PORT / DB_USER / DB_PASSWORD / DB_NAME | PostgreSQL 连接 | — |
| DB_SCHEMA | 业务 schema，启动时自动创建 | public |
| DB_SSLMODE | 数据库 SSL 模式；生产建议 require 或 verify-full | require |
| UPLOAD_DIR | 附件存放目录 | data/uploads |
| UPLOAD_ALLOWED_EXTS | 可选，从内置白名单中收窄允许的附件扩展名（逗号分隔，如 `jpg,png,mp3,mp4,pdf`） | 空（使用全部内置类型） |
| COOKIE_SECURE | 仅 HTTPS 下发送会话 Cookie，并下发 HSTS；本地 http 开发设为 false | true |
| SESSION_DAYS | 会话最长有效期（天）；连续 24 小时无操作也会失效 | 7 |
| TRUSTED_PROXIES | 可信反向代理 IP/CIDR，逗号分隔 | 空（不信任 X-Forwarded-For） |
| ALLOWED_ORIGINS | 额外允许的写请求来源，逗号分隔（如 https://blog.example.com） | 空 |

## 数据与接口

- 迁移在启动时自动执行，表建在 DB_SCHEMA 下；分类会种子写入四个。
- 除登录与健康检查外都需要登录：
  - 所有接口只使用 GET 与 POST（不使用 PUT / PATCH / DELETE）
  - POST /api/auth/login、POST /api/auth/logout、POST /api/auth/password、GET/POST /api/auth/me
  - GET/POST /api/posts、GET /api/posts/:slug、POST /api/posts/:id（更新）、POST /api/posts/:id/delete（删除）
  - GET /api/categories、GET /api/tags、POST /api/preview
  - POST /api/uploads（返回 url / mime / kind / name / size）、GET /uploads/*（受保护，支持 Range）
- 会话最长保留 `SESSION_DAYS` 天，连续 24 小时无请求会自动失效；过期会话每 6 小时清理一次。
- `POST /api/auth/password` 请求体为 `{ "old_password": "...", "new_password": "..." }`；新密码至少 12 个字符、最多 72 字节，修改成功后撤销该用户全部旧会话并换发当前设备 Cookie。
- 列表使用游标分页（cursor + limit），默认 6 条。
- `/api/auth/login` 按来源 IP 限流（10 次/分钟）并带全局限速；`/api/health` 同样有限流与 5 秒缓存；JSON 请求体上限 2MB，登录 8KB。

## 附件上传

- 内置白名单：图片 `jpg / png / webp / gif`，音频 `mp3 / m4a / wav / ogg / flac / aac`，视频 `mp4 / webm / mov`，文档 `pdf / txt / md / doc / docx / xls / xlsx / ppt / pptx / zip`
- 扩展名必须在白名单内，同时用文件头嗅探真实类型，伪装扩展名会被拒绝；`txt / md` 只接受纯文本 / Markdown
- 大小上限：图片 10MB，音频 / 视频 200MB，文档 50MB
- 需要收窄类型时设置 `UPLOAD_ALLOWED_EXTS`（只能从内置白名单里选，写错会在启动时报错）
- 前端按返回的 `kind` 插入：图片用图片节点，音视频用原生 `audio` / `video` 播放器，其他附件用链接
- 文档类附件以 `Content-Disposition: attachment` 下载；所有附件响应带固定 Content-Type、`nosniff` 与 `default-src 'none'; sandbox` CSP
- 上传超过 24 小时且不再被任何文章引用的附件，会由后台维护任务清理（启动时及每 6 小时一次）
- 能否播放取决于浏览器对编码的支持（推荐 MP4/H.264 + AAC、WebM、MP3）

## 编辑器约定

富文本与 Markdown 是两份独立内容，切换只换视图，不会互相转换。发布时以「展示格式」为准：

- 展示格式 = 富文本：公开页使用 content_html
- 展示格式 = Markdown：公开页在读取时渲染 content_md

因此只编辑一边时，另一边会过时；发布前请确认展示格式对应的内容不为空。

## 已知限制

- 只支持单用户，没有注册与找回密码入口（忘记密码只能手动处理数据库）
- 限流为单进程内存计数，重启后清零；多实例部署需在反向代理或共享存储层限流
- 搜索为 ILIKE 简单匹配，够个人博客使用
- 附件存本地卷，未接对象存储
- 上传的非媒体附件未做病毒扫描（单管理员自用场景）
- 音视频是否可播放取决于浏览器对编码的支持
- 公式在阅读端用 KaTeX 渲染，编辑器内以 `$...$` 文本形式保留

## 设计稿

design/homepage.html 是主页设计稿，design/spec.html 是说明文档，可作为样式参考。
