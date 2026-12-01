# scorpio-lowcode

第一刀后端只实现正式 API 契约里已经写明路径和行为的登录、冷启动与平台治理。产品对外基路径是 `/api/v1`。

## 顶层目录

| 路径 | 含义 |
|---|---|
| `server/cmd/scorpio` | 服务进程。启动时做冷启动检查，并监听 HTTP |
| `server/internal/httpapi` | 与 `/api/v1` 对应的处理层。前端只依赖这些 HTTP 路径 |
| `server/internal/store` | 存储访问 |
| `server/internal/schema/migrations` | 版本化 DDL |
| `server/internal/config` | 进程配置。会话时长在这里是运维取值，不是产品规则 |
| `server/internal/secret` | 口令哈希与会话令牌。不记录口令原文 |

本刀不创建 `web/`。前端不引用 Go 包，只调用 `/api/v1`。

`GET /api/v1/dicts` 与 `GET /api/v1/dicts/{dictId}/items` 是已写出的只读路径。没有数据时返回空列表。字典的维护写入没有已写出的请求路径，因此没有 POST 或 PUT。

## 测试

```bash
cd server && go test ./...
```

## 冷启动与会话

尚无平台管理者时，进程只在同时提供环境变量 `SCORPIO_BOOTSTRAP_USERNAME` 和 `SCORPIO_BOOTSTRAP_PASSWORD` 时创建第一位管理者，并要求首次改口令。不创建租户，不编造口令，也不把口令写进仓库。

`SCORPIO_SESSION_TTL_SECONDS` 的缺省是 `28800`（8 小时）。这是运维缺省，不是已批准的产品数字。设为 `2592000`（30 天）时进程拒绝启动。没有产品内的会话时长配置接口。

会话使用 HttpOnly cookie `scorpio_session`。变更请求另需请求头 `X-CSRF-Token`，值来自非 HttpOnly cookie `scorpio_csrf`。这是 cookie 会话的实现防护，不是正式契约里的新字段。

## 本刀没有的接口

添加平台管理者、口令开关、忘记密码、个人中心改口令、组织删除、角色删除、人员取消停用、组织或角色停用、租户重新启用、租户删除、`switchTenant`，都没有已批准路径，因此没有对应路由。人员身份模型 R1 / R2 与多归属缺口 M-1 也没有实现。
