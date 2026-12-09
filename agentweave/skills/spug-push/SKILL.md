---
name: spug-push
description: "Guide and implement Spug Push (push.spug.cc) integrations across all official channels in application code: SMS verification (/sms), email verification (/mail), template notifications & alerts (/send), direct push to self or recipients (/xsend for App/voice/email/WeChat/DingTalk/Feishu/WeCom), delivery-status queries (/request/query), recent 30-day send-history queries (/request/history), credential & IP allowlist setup, error handling, and mocked tests (Spug 推送助手、push.spug.cc、短信验证码、邮件验证码、通知告警、群机器人与 APP 推送、发送状态与历史查询)."
---

# Spug 推送助手接入

在现有项目中编写 Spug 推送助手（`push.spug.cc`）的接入代码。先检查项目语言、HTTP 客户端、配置方式和测试习惯，再按场景读取对应参考文档；优先复用项目已有依赖和代码模式。

## 官方入口与防过期核查

> 基线核对日期：2026-12-08。接口字段、通道限制或白名单规则可能调整，实现前请先核对对应官方网页：

- 官方文档总入口：[快速开始](https://push.spug.cc/guide/start)
- 短信验证码：[/guide/sms](https://push.spug.cc/guide/sms) · 邮件验证码：[/guide/mail](https://push.spug.cc/guide/mail)
- 通知与告警：[/guide/send](https://push.spug.cc/guide/send) · 直接发消息：[/guide/xsend](https://push.spug.cc/guide/xsend)
- 状态查询：[/guide/request/query](https://push.spug.cc/guide/request/query) · 历史查询：[/guide/request/history](https://push.spug.cc/guide/request/history) · 故障排查：[/guide/troubleshooting](https://push.spug.cc/guide/troubleshooting)

## 按场景选择接口与参考文档

只读取本次任务需要的参考文件，不要一次加载全部：

| 业务需求 | 接口路径 | 读取文档 |
| --- | --- | --- |
| 短信验证码、邮件验证码 | `POST /sms/<TEMPLATE_CODE>`、`POST /mail/<TEMPLATE_CODE>` | [references/verification.md](references/verification.md) |
| 模板通知与告警（预设接收组与变量/函数） | `POST /send/<TEMPLATE_CODE>` | [references/notifications.md](references/notifications.md) |
| 免模板直接发消息（发给自己或指定对象：APP/语音/邮件/公众号/企微/钉钉/飞书，不含短信） | `POST /xsend/<TOKEN_OR_APP_KEY>` | [references/notifications.md](references/notifications.md) |
| 查询发送状态、最近 30 天短信/邮件历史、排错 | `POST /request/query`、`POST /request/history` | [references/query-and-troubleshooting.md](references/query-and-troubleshooting.md) |

## 核心凭证与安全边界

- **严格区分三类凭证**（全部放在服务端环境变量或密钥系统，绝不写入源码、前端网页、移动端安装包、日志或提交）：
  - **模板编码 `<TEMPLATE_CODE>`**：用于 `/sms`、`/mail`、`/send`；绝不接收外部业务请求传入的任意 URL。
  - **账户级开发者 Token**（控制台「凭证管理」）：可用于 `/xsend`、`/request/query`、`/request/history`。
  - **App Key**：可用于 `/xsend`（受通道与有效期限制），**不可用于 `/request/query` 或 `/request/history`**。
- **IP 白名单前置**：调用 `/sms`、`/mail`，或 `/send` 命中短信/内置模板 7 语音验证码时，必须先将业务服务器出口 IP（单 IP、CIDR 或 `*`）加入控制台「IP 白名单」；`/xsend` 无需配置 IP 白名单。
- **受理不等于送达**：发送接口返回 `code: 200` 只代表平台已受理，需保存 `request_id`，必要时通过 `/request/query` 获取每条通道的最终结果；不确定是否已受理时先查原 `request_id`，勿盲目重发。
- **默认 `POST` JSON**：统一用 `POST` + `Content-Type: application/json`，不把手机号、验证码或凭证拼进 URL 或日志；日志只保留 `request_id`、时间与脱敏目标。
- **测试不真发**：用项目现有测试工具 mock HTTP 响应，至少覆盖成功和错误分支；除非用户明确要求，绝不触发真实推送。

## 输出要求

直接修改项目代码或给出符合目标语言/框架习惯的最小实现；明确列出所需环境变量、是否需要 IP 白名单、函数入参/返回值、错误行为以及核对用的官方页面链接。
