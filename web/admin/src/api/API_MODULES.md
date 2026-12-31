# 管理后台原生 API

统一前缀 `/v1`，成功响应 `code: 0`。模块直接调用本项目 `service/*/api/*.api` 定义的接口。

| 模块 | 业务前缀 |
| --- | --- |
| auth、sliderCaptcha、settings | `/rbac/auth`、`/rbac/captcha`、`/rbac/settings` |
| user、role、menu | `/rbac/users`、`/rbac/roles`、`/rbac/menus` |
| icons | `/rbac/system/icons` |
| community | `/blog/admin/community` |
| article | `/blog/admin/articles`、`/blog/assets/upload` |
| project | `/blog/admin/projects`、`/blog/admin/projects/detail`、`/blog/admin/projects/save`、`/blog/admin/projects/delete` |
| category、tag、statistics | `/blog/categories`、`/blog/tags`、`/blog/statistics` |
| documents | `/product/admin/manuals` |
| downloads | `/product/admin/releases`、`/file/upload` |
| website | `/product/content`、`/file/settings` |
| upload | `/file/upload` |

GET 使用 query；写操作使用 POST JSON，上传使用 multipart。文章保存发送 `requestID`、`version` 和 `input`，动作统一发送 `action`；文档写入发送 `revision`。ID 和版本在 UI 保留字符串，提交使用本应用 `src/utils/native-api.mjs` 精确编码为 JSON 数字。

登录返回 Bearer token，启用 TOTP 时敏感操作请求携带六位验证码。rbac API 签发的 HttpOnly Cookie 为图片与下载提供同一原生凭据；不读取旧 Cookie，不重写旧 API。浏览器权限名称与新 RPC 的权限契约一致。

## 文章批量操作

浏览器在本地读取 ZIP。每次最多 100 篇 UTF-8 Markdown，压缩包上限 50 MiB，解压总量上限 100 MiB。用户确认后，仅上传选中文章引用的图片和附件。缺失资源保留原链接，并在预览中提示。

- `POST /v1/blog/admin/articles/import` 接收 `items`，每项含 `requestID` 和 `input`。需要文章创建权限，每次请求最多 100 篇、8 MiB。只创建草稿。失败项在当前窗口内重试时复用原编号。重新打开同一个 ZIP 会开始新的导入。
- `POST /v1/blog/admin/articles/batch-action` 接收 `action` 和 `items`，每项含 `id`、`version`、`requestID`。需要文章删除权限，每次最多 50 篇。`delete` 移入回收站，`restore` 恢复为草稿，`purge` 彻底删除已在回收站且版本匹配的文章。清空前会获取整个回收站的 ID 和版本，确认后分批处理。

两个接口都按文章独立提交，返回 `data.items`，每项的 `message` 为空表示成功。
