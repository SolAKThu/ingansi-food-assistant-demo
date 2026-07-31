# 食在静安：上海本地美食问答助手

面向静安寺核心商圈的本地美食问答 MVP。用户可以询问“推荐几家静安寺附近日料”“樱町寿司好吃吗”，系统会返回有门店卡片和评论主题证据支撑的回答。管理员可以登录后台、导入演示数据、查看数据版本和导入结果。

> 本项目仅含虚构或脱敏的演示门店与评论主题摘要，**不是实时大众点评数据服务**。项目不抓取、不缓存、不展示大众点评的门店页、评论原文、用户信息或图片。未来接入真实数据前，必须先取得明确的书面授权，并遵循授权范围与内容使用边界。

## 功能概览

- 匿名问答：默认以静安寺为中心、2 公里范围检索，推荐最多 5 家门店。
- 可追溯回答：每次回答可展示门店名称、地址、距离、评分、人均、优缺点主题、数据版本和更新时间。
- 有限结论：对于“某店好吃吗”，仅根据名称或别名匹配到的演示数据及正负主题摘要回答；没有数据或名称歧义时会明确说明，不编造结论。
- 双 CSV 导入：管理员一次上传门店 CSV 与评论主题摘要 CSV；服务端校验后原子创建并启用一个数据版本，失败时可下载错误报告。
- 管理后台：管理员登录、数据版本、数据导入、门店与主题查看，以及导入审计记录。
- AI 可选增强：配置 DeepSeek API 后，模型只能调用后端提供的两个只读工具来检索门店与证据；未配置密钥、超时或模型结果缺少证据时，自动降级为本地确定性回答。

## 数据与隐私边界

| 项目 | 当前 MVP 的约束 |
| --- | --- |
| 覆盖范围 | 静安寺核心商圈的 30 家虚构/脱敏演示门店 |
| 评论数据 | 约 300 条评论主题摘要；仅保存情感、主题、提及次数和短摘要 |
| 不保存的数据 | 评论原文、用户信息、图片、真实大众点评页面内容 |
| 数据更新 | 由管理员通过双 CSV 导入创建版本；新版本成功后成为当前版本 |
| 匿名会话 | 仅保存在浏览器当前会话的最近 6 轮（12 条消息），不写入服务端数据库 |

## 技术架构

```text
浏览器（Vue 3 + TypeScript + Pinia + Element Plus）
        │  /api 反向代理
        ▼
API（Go + Gin） ── Handler → Service → Repository ── MySQL 8.4
        │
        ├─ 本地检索、排序、别名匹配、证据组装
        └─ 可选：DeepSeek Chat Completions
                   └─ 仅可调用 search_restaurants / get_restaurant_evidence
```

前端不接触 API 密钥。`DEEPSEEK_API_KEY` 仅由 API 容器从环境变量读取；模型不能直接访问数据库、网页或任意 HTTP 地址。

## 目录说明

```text
.
├─ backend/                 Go API、数据库模型、导入服务与演示 CSV
│  ├─ cmd/api/              API 入口
│  ├─ internal/             Handler / Service / Repository 分层实现
│  ├─ data/                 restaurants.csv、review_summaries.csv
│  └─ README.md             后端本地开发说明
├─ frontend/                Vue 3 单页应用和管理后台
│  ├─ src/views/            问答、登录、版本、导入与门店页面
│  └─ src/components/       门店卡片、证据面板和后台组件
├─ docker-compose.yml       Web、API、MySQL 一键编排
├─ .env.example             可提交的环境变量模板
└─ README.md                本文档
```

## 快速开始（Docker Compose，推荐）

### 1. 前置条件

- 已安装并启动 Docker Desktop。
- Windows PowerShell、macOS Terminal 或 Linux Shell。
- 端口 `5173`、`8080`、`3306` 未被其他程序占用。

在项目根目录执行：

```powershell
Set-Location 'D:\AAA-project\eat agent'
```

如果 `docker` 没有加入 Windows 的 PATH，可把下面命令中的 `docker compose` 替换成：

```powershell
& 'D:\DockerDesktop\resources\bin\docker.exe' compose
```

### 2. 创建本地配置

首次使用时复制模板（已经有 `.env` 时不要覆盖）：

```powershell
Copy-Item .env.example .env
```

打开 `.env`，至少修改以下项目：

```dotenv
MYSQL_PASSWORD=请设置数据库密码
MYSQL_ROOT_PASSWORD=请设置数据库 root 密码
JWT_SECRET=请设置足够长的随机字符串
ADMIN_USERNAME=admin
ADMIN_PASSWORD=请设置管理员登录密码
```

可选配置 AI 增强问答：

```dotenv
DEEPSEEK_API_KEY=你的 DeepSeek API 密钥
DEEPSEEK_MODEL=deepseek-v4-pro
DEEPSEEK_BASE_URL=https://api.deepseek.com/beta
DEEPSEEK_THINKING_MODE=disabled
DEEPSEEK_REASONING_EFFORT=high
DEEPSEEK_TIMEOUT_SECONDS=15
```

`DEEPSEEK_THINKING_MODE=disabled` 是默认值，可避免延长工具问答的等待时间。即使不填 `DEEPSEEK_API_KEY`，项目也可以运行：问答会使用门店与主题摘要生成本地证据型回答。

> `.env` 含真实密码与 API 密钥，已被 `.gitignore` 排除。请勿提交、发送或截图其中的值；如密钥曾泄露，请立即到对应平台撤销并重新生成。

### 3. 构建并启动服务

```powershell
docker compose up --build -d
docker compose ps
```

预期看到三个服务：

| 服务 | 作用 | 端口 |
| --- | --- | --- |
| `web` | Nginx 托管的 Vue 前端 | `http://localhost:5173` |
| `api` | Go REST API | `http://localhost:8080` |
| `db` | MySQL 8.4 | `localhost:3306` |

检查 API 健康状态：

```powershell
Invoke-RestMethod http://localhost:8080/healthz
```

返回的 `data.status` 为 `ok` 即表示 API 已启动。浏览器打开 [http://localhost:5173](http://localhost:5173)。

### 4. 导入演示数据

容器首次启动时只建表和创建管理员，默认不会自动导入数据。请按以下步骤导入：

1. 在浏览器打开 [http://localhost:5173/admin/login](http://localhost:5173/admin/login)。
2. 使用 `.env` 中的 `ADMIN_USERNAME` 和 `ADMIN_PASSWORD` 登录。
3. 进入“数据导入”。
4. 填写一个未使用过的版本编码，例如 `demo-jingansi-v1`，并填写展示名称，例如“静安寺演示数据 V1”。
5. 分别选择以下两个文件：
   - `backend/data/restaurants.csv`
   - `backend/data/review_summaries.csv`
6. 点击“开始导入”，确认结果为 `completed`。
7. 返回首页 [http://localhost:5173](http://localhost:5173)，即可开始问答。

也可以设置 `SEED_DEMO_DATA=true` 后重建 API 容器，让 API 在**空版本**的首次启动时导入内置演示数据；日常演示更推荐通过后台导入，以便查看完整导入流程和版本记录。

### 5. 体验问答

首页可直接输入：

```text
推荐几家静安寺附近日料
樱町寿司好吃吗
不存在的店好吃吗
```

问答结果中的“数据版本”和“评论主题证据”是判断依据。卡片中的评分、评论量、人均和地址都属于演示数据，不应被当作真实经营信息。

## 管理后台使用说明

| 页面 | 地址 | 用途 |
| --- | --- | --- |
| 问答首页 | `/` | 匿名提问、查看推荐卡片和证据 |
| 管理员登录 | `/admin/login` | 使用 `.env` 中的管理员账号登录 |
| 工作台 | `/admin/overview` | 查看数据版本概览和快捷入口 |
| 数据版本 | `/admin/versions` | 查看已导入的版本及当前生效版本 |
| 数据导入 | `/admin/imports` | 上传一组 CSV、查看任务状态、下载失败行报告 |
| 门店与主题 | `/admin/restaurants` | 按数据版本浏览门店与正/负/中性主题 |

新数据版本导入成功后，服务端会在同一事务中写入门店和主题摘要，并将该版本切换为当前版本；旧版本保留为归档版本，便于追溯。

## CSV 导入契约

一次导入必须同时提供两个 UTF-8 CSV 文件（总大小不超过 10 MB）。首行必须与下列标题完全一致。

### 门店文件 `restaurants_file`

```csv
name,aliases,cuisine,address,latitude,longitude,avg_price,rating,review_count
```

- `name`、`cuisine`、`address` 不能为空。
- `aliases` 使用 `|` 分隔多个别名，例如 `樱町|Sakura Sushi`。
- 纬度必须在 `30–32`，经度必须在 `120–122`。
- `avg_price` 和 `review_count` 必须为非负数；`rating` 必须在 `0–5`。
- 同一文件内门店名称不能重复。

### 评论主题摘要文件 `review_summaries_file`

```csv
restaurant_name,sentiment,topic,mention_count,summary
```

- `restaurant_name` 必须能在同一批门店文件中找到。
- `sentiment` 仅允许 `positive`、`neutral`、`negative`。
- `topic`、`summary` 不能为空；`mention_count` 必须为正整数。
- 同一门店的主题不可重复。

若任何字段校验失败，整组数据不会部分写入；后台会提供包含文件名、行号和错误原因的 CSV 报告下载。

## API 概览

所有业务响应使用统一信封：成功为 `{ "request_id": "…", "data": { … } }`，失败为 `{ "request_id": "…", "error": { "code": "…", "message": "…" } }`。

| 方法 | 路径 | 鉴权 | 说明 |
| --- | --- | --- | --- |
| `GET` | `/healthz` | 否 | API 健康检查 |
| `POST` | `/api/v1/chat/messages` | 否 | 问答；接收 `message`、最多 12 条 `history` 和可选 `location_hint` |
| `GET` | `/api/v1/restaurants` | 否 | 当前版本门店检索；支持 `q`、`cuisine`、`lat`、`lng`、`radius_m`、`limit` |
| `GET` | `/api/v1/restaurants/:id` | 否 | 门店详情及主题证据 |
| `POST` | `/api/v1/admin/auth/login` | 否 | 管理员登录，返回 JWT |
| `GET` | `/api/v1/admin/data-versions` | Bearer JWT | 查看数据版本 |
| `GET` | `/api/v1/admin/data-versions/:id/restaurants` | Bearer JWT | 查看某版本的门店与主题 |
| `POST` | `/api/v1/admin/imports` | Bearer JWT | 上传双 CSV 数据包 |
| `GET` | `/api/v1/admin/imports/:id` | Bearer JWT | 查询导入任务 |
| `GET` | `/api/v1/admin/imports/:id/errors` | Bearer JWT | 下载导入失败行报告 |

问答请求示例：

```bash
curl -X POST http://localhost:8080/api/v1/chat/messages \
  -H "Content-Type: application/json" \
  -d '{"message":"推荐几家静安寺附近日料","history":[]}'
```

返回的 `data` 包含 `answer`、`recommendations`、`evidence`、`data_version`、`notices` 与 `used_fallback`。`used_fallback=true` 表示本次没有采用外部模型的回答，但推荐与证据仍来自当前数据版本。

## AI 调用与降级策略

当且仅当 API 服务端拥有 `DEEPSEEK_API_KEY` 时，普通推荐类问题才会调用 DeepSeek。模型只拥有以下两项严格参数校验的只读能力：

- `search_restaurants`：按菜系、关键词、距离和评分条件检索当前版本门店。
- `get_restaurant_evidence`：取得已检索门店的正面、负面和中性主题摘要。

系统会拒绝未调用工具、缺少证据、参数不合法或超时的模型结果，并回退到本地回答。单店“好吃吗”问题始终优先使用本地名称/别名匹配与证据逻辑，避免模型为未知门店生成评价。

有关工具调用协议，请参考 [DeepSeek Function Calling 文档](https://api-docs.deepseek.com/guides/tool_calls/)；代码使用官方 beta 端点 `https://api.deepseek.com/beta`。

## 本地开发与测试

### 后端

需要 Go 1.26 和可访问的 MySQL。复制 `backend/.env.example` 为 `backend/.env` 后配置数据库与管理员凭据：

```powershell
Set-Location backend
go mod download
go test ./...
go vet ./...
go run ./cmd/api
```

### 前端

需要 Node.js 22：

```powershell
Set-Location frontend
npm install
npm run typecheck
npm run test:api-adapter
npm run build
npm run dev
```

Vite 开发服务器会把 `/api` 转发给 `http://localhost:8080`。前端只使用相对 API 路径，不能也不会读取服务端密钥。

## 常见问题

### `api` 或 `web` 容器不断重启

先查看容器日志，而不是反复删除数据卷：

```powershell
docker compose logs api --tail=100
docker compose logs web --tail=100
```

常见原因是 `.env` 缺少 `JWT_SECRET`、`ADMIN_PASSWORD`，或数据库保留卷中的 MySQL 密码与当前 `.env` 不一致。已有演示数据时，请优先恢复与现有 MySQL 卷一致的凭据；不要在不确认数据可丢弃的情况下执行会删除卷的命令。

### 页面无法打开或端口冲突

```powershell
docker compose ps
docker compose logs --tail=100
```

若 `5173` 被占用，可在 `.env` 中改为未占用端口，例如 `WEB_PORT=5174`，随后重建 Web 服务：

```powershell
docker compose up -d --force-recreate web
```

### 显示“AI 服务暂不可用”或等待较久

1. 检查 `.env` 是否已配置有效的 `DEEPSEEK_API_KEY`，并确认对应平台账户有可用的 API 额度和网络访问权限。
2. 保持 `DEEPSEEK_BASE_URL=https://api.deepseek.com/beta`，不要改为网页地址或其他代理地址。
3. 默认使用 `DEEPSEEK_THINKING_MODE=disabled`；如开启 `enabled`，等待时间可能更长。
4. 修改 `.env` 后执行 `docker compose up -d --force-recreate api`，让容器读取新环境变量。
5. 即使外部 AI 不可用，本地证据型回答仍应可用；如果提示没有数据版本，请先导入演示 CSV。

### 修改了 `.env` 却没有生效

环境变量只在容器创建时读取。修改后执行：

```powershell
docker compose up -d --force-recreate api
```

如果修改了前端端口，则重建 `web`；如果修改了数据库初始化用户或密码，且数据库卷已经存在，请先评估现有数据与账户状态，避免直接删除卷。

## 停止与清理

停止服务但保留数据库数据：

```powershell
docker compose down
```

`mysql_data` 是持久化卷。只有在确认不需要保留所有本地数据库数据时，才应自行删除该卷。

## 发布前安全检查

准备上传 GitHub 时，请仅提交 `.env.example`，绝不能提交真实 `.env`、Docker 数据卷、构建产物或 API 密钥。提交前可执行：

```powershell
git status --ignored
git check-ignore .env
```

确认 `.env` 被忽略后，再审查暂存区内容：

```powershell
git diff --cached --check
git diff --cached
```

本项目目前未声明开源许可证；在公开发布前，请由项目所有者确定许可证、隐私说明和真实数据的授权材料。
