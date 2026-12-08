# 短信验证码与邮件验证码

> 核对日期：2026-12-08。实现前可按文末官方链接复查字段与限制。

## 前置条件（通用）

- 均使用平台官方模板，无需申请签名或等待审核，模板内容不可修改。
- 调用 `/sms` 或 `/mail` 前，**必须**将业务服务器出口 IP（单个 IP、CIDR 网段或 `*`）加入控制台「IP 白名单」。
- 模板编码属于调用凭证，必须仅保存在业务服务端，绝不放入网页或移动端安装包；优先只配置模板编码并由代码拼接固定前缀。

## 1. 短信验证码（`/sms`）

官方文档：[短信验证码](https://push.spug.cc/guide/sms)

```text
POST https://push.spug.cc/sms/<TEMPLATE_CODE>
Content-Type: application/json
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `TEMPLATE_CODE` | string | 是 | 路径参数，短信模板编码 |
| `to` | string | 是 | 接收手机号（11 位数字）；多个用英文逗号分隔，单次最多 5 个 |
| `code` | string | 是 | 4 至 6 位数字或字母验证码 |
| `number` | string | 否 | 选用「自定义有效期模板」时必填，表示有效分钟数；固定有效期模板默认 10 分钟，无需传 |

> 历史欢迎语模板仍可兼容原编码和参数调用，但发送时会忽略 `name`；新接入不要强制要求或校验 `name`。

请求与受理成功示例：

```json
{"to": "13800000000", "code": "153146"}
```

```json
{"code": 200, "msg": "请求成功", "request_id": "N6KQ8m2W4xY7p9aB"}
```

## 2. 邮件验证码（`/mail`）

官方文档：[邮件验证码](https://push.spug.cc/guide/mail)

```text
POST https://push.spug.cc/mail/<TEMPLATE_CODE>
Content-Type: application/json
```

平台提供中文和英文两种官方邮件模板，内容不可修改。

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `TEMPLATE_CODE` | string | 是 | 路径参数，邮件模板编码 |
| `to` | string | 是 | 收件邮箱；多个用英文逗号分隔，单次最多 10 个 |
| `scene` | string | 是 | 验证场景，最多 12 个字符，不得包含链接或域名 |
| `code` | string | 是 | 4 至 6 位数字或字母验证码 |
| `minute` | string | 是 | 验证码有效分钟数，支持数字或中文数字 |

请求示例：

```json
{"to": "user@example.com", "scene": "登录验证", "code": "153146", "minute": "5"}
```

受理成功响应同上（返回 `code: 200` 与 `request_id`）。若状态查询显示成功但收件箱未见邮件，提示排查垃圾邮件箱与企业邮箱拦截策略。

## 官方来源

- [短信验证码](https://push.spug.cc/guide/sms)
- [邮件验证码](https://push.spug.cc/guide/mail)
