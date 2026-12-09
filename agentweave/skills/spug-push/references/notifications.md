# 通知与告警（`/send`）与直接发消息（`/xsend`）

> 核对日期：2026-12-08。实现前可按官方链接复查字段、通道枚举与内置函数。

## 1. 通知与告警（`/send`）

官方文档：[通知与告警](https://push.spug.cc/guide/send)

适用于在控制台预先配置好接收人/分组与消息模板的场景，调用方每次只传动态变量：

```text
POST https://push.spug.cc/send/<TEMPLATE_CODE>
Content-Type: application/json
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `TEMPLATE_CODE` | string | 是 | 路径参数，通知模板编码 |
| JSON 请求体 | object | 否 | 属性名与模板中的 `${变量名}` 对应（区分大小写）；无变量时可不传 |

- 推荐 `POST` + JSON（接口也兼容查询参数与表单）。
- **IP 白名单注意**：条件匹配后，若实际接收通道包含短信或内置模板 7 语音验证码，发送账户的 IP 白名单必须包含调用方出口 IP，否则整次请求均不发送；其他通道无需配置白名单。
- **变量与内置函数**：模板支持嵌套对象/数组变量（见 [变量与嵌套数据](https://push.spug.cc/guide/send/variables)）以及轻量格式化函数 `utc_to_cst`、`datetime`、`date`、`time`、`upper`、`lower`、`truncate`、`unpack_and_join`（见 [内置函数](https://push.spug.cc/guide/send/functions)）。条件判断、金额计算等业务逻辑应在调用方算好再传入。

## 2. 直接发消息（`/xsend`）

官方文档：[直接发送消息](https://push.spug.cc/guide/xsend)

免建模板，直接推送给自己的个人渠道或指定的推送对象；**暂不支持短信**，所有通道均**无需配置出口 IP 白名单**。

```text
POST https://push.spug.cc/xsend/<TOKEN_OR_APP_KEY>
Content-Type: application/json
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `TOKEN_OR_APP_KEY` | string | 是 | 路径参数，账户开发者 Token 或 App Key |
| `title` | string | 是 | 消息标题，最多 32 个字符（超出截断） |
| `content` | string | 否 | 消息正文 |
| `type` | string | 否 | 格式：`text`（默认）或 `markdown` |
| `channel` | string | 否 | 指定自己的通道，多个用英文竖线 `|` 分隔；**不可与 `targets` 同传** |
| `targets` | string | 否 | 从控制台「推送对象」复制的发送编码，多个用英文逗号 `,` 分隔；可混合多渠道对象，不含短信 |
| `tags` | string | 否 | 仅 APP 显示的标签；最多 3 个，每个最多 6 汉字或 12 英文字符，英文逗号分隔（所有通道均会校验合法性） |

### `channel` 可选枚举值

| 值 | 通道 |
| --- | --- |
| `app` | 当前账户的 Spug APP 可通知设备 |
| `voice` | 语音电话 |
| `mail` | 邮件 |
| `wx_mp` | 微信公众号 |
| `wx` | 企业微信机器人 |
| `dd` | 钉钉群机器人 |
| `fs` | 飞书群机器人 |

### 常见易错点

- 发往 Spug APP 时应显式传 `"channel": "app"`（手机号注册账户的默认通道可能是短信，无法用于 `/xsend`）。
- 使用 App Key 时，所发通道或 `targets` 涉及的全部通道均须在 App Key 权限范围内；`targets` 含无效/短信对象或与 `channel` 同传会直接报错，不会自动改发给自己。
- 成功响应同样返回 `code: 200` 与 `request_id`，后续通过 `/request/query` 查各通道明细。

## 官方来源

- [通知与告警](https://push.spug.cc/guide/send)
- [变量与嵌套数据](https://push.spug.cc/guide/send/variables)
- [内置函数](https://push.spug.cc/guide/send/functions)
- [直接发送消息](https://push.spug.cc/guide/xsend)
- 通道配置：[Spug APP](https://push.spug.cc/guide/channels/app)、[企业微信](https://push.spug.cc/guide/channels/wecom)、[钉钉](https://push.spug.cc/guide/channels/dingtalk)、[飞书](https://push.spug.cc/guide/channels/feishu)
