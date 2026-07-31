# 上海本地美食问答助手 API

Go 1.26、Gin、GORM 与 MySQL 后端。仅处理虚构/脱敏门店资料和评论主题摘要；不抓取、不保存或展示大众点评页面、评论原文、用户资料与图片。

## 启动

复制 `.env.example` 为 `.env`，必须设置 `JWT_SECRET` 和 `ADMIN_PASSWORD`，再配置 MySQL。默认不导入数据；如需本地演示，可显式设置 `SEED_DEMO_DATA=true`。

```powershell
go mod tidy
go run ./cmd/api
```

可选的 AI 问答使用 DeepSeek V4-Pro。配置 `DEEPSEEK_API_KEY` 后，服务会请求 `DEEPSEEK_BASE_URL`（默认 `https://api.deepseek.com/beta`）下的 Chat Completions 接口；未配置密钥或供应商调用失败时，接口会返回本地确定性回答。

`DEEPSEEK_THINKING_MODE` 仅接受 `disabled`（默认）或 `enabled`。默认禁用延长思考，以降低工具调用延迟；只有启用思考模式时才会发送 `DEEPSEEK_REASONING_EFFORT`。

服务监听 `http://localhost:8080`，健康检查为 `GET /healthz`。

## 接口与导入契约

业务接口在 `/api/v1` 下。成功响应为 `{ "request_id": "...", "data": ... }`，失败响应为 `{ "request_id": "...", "error": { "code": "...", "message": "..." } }`。

- `POST /chat/messages`：`message`、最多 12 条 `history` 和可选 `location_hint`；回答包含 `recommendations`、`evidence`、`data_version` 与 `used_fallback`。
- `GET /restaurants`、`GET /restaurants/:id`：返回门店卡片及按正面、负面、中性分组的主题摘要。
- `POST /admin/auth/login`：返回 `access_token`、`token_type`、`expires_in` 和 `admin`。
- `POST /admin/imports`：JWT 保护的单次双 CSV 原子导入。multipart 字段为 `version_code`、`display_name`、`restaurants_file`、`review_summaries_file`。
- `GET /admin/imports/:id`、`GET /admin/imports/:id/errors`、`GET /admin/data-versions`、`GET /admin/data-versions/:id/restaurants`：JWT 保护的管理接口。

门店 CSV 标题必须为：`name,aliases,cuisine,address,latitude,longitude,avg_price,rating,review_count`。

评论主题 CSV 标题必须为：`restaurant_name,sentiment,topic,mention_count,summary`；情绪值只能是 `positive`、`neutral` 或 `negative`。
