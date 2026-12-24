# 安全策略

## 支持版本

| 版本 | 状态 |
|---|---|
| `0.3.x`（`dev` 分支，对齐 Xray-core 26.12.22） | 接受安全修复 |
| `0.2.x`（最新已发布 `0.2.1`） | 仅接受严重安全修复 |
| `0.1.x` 及更早 | 不再维护 |

## 报告漏洞

请通过 GitHub 的**私密安全公告**提交，不要公开建 Issue：

https://github.com/FGBraKing/XrayForge/security/advisories/new

报告内容建议包含：复现步骤、影响范围、触发路径、预期与实际行为，以及可复现的最小样例。

> **切勿附带真实 Xray 配置或凭据。** 提交前请把 `id`、`password`、`privateKey`、
> `publicKey`、`shortId`、`psk`、`seed` 等字段值替换为占位符（如 `CHANGE_ME`），
> 并删除服务器地址、域名与邮箱等可识别信息。

维护者会在收到报告后尽快确认，并在修复发布后与报告者协调公开时间。

## 本项目的安全边界

- XrayForge 是**本地配置构建与管理工具**，不启动、不守护、不部署 Xray 进程，
  运行期不需要网络访问；原生校验只调用 `xray version` 与 `xray run -test -c <临时文件>`。
- 诊断日志、错误与崩溃信息应对 `id`、`password`、`privateKey` 等凭据字段脱敏
  （见 [docs/spec.md](docs/spec.md) N-5 与 `internal/validation/redact.go`）。
  如果你发现任何凭据被写入日志、报错或崩溃堆栈，请按上述渠道报告。
- 应用数据目录 `~/.xrayforge/`（目录 `0700`、文件 `0600`）**以明文保存配置凭据**，
  不会加密；请自行限制目录权限，并按敏感数据管理备份。
- 只导入来源可信的配置文件；内置模板与测试样本中的 UUID、密码、私钥均为占位值或
  上游公开示例值，不可直接用于生产环境（见 [NOTICE](NOTICE)）。
