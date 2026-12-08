# 查询发送状态、发送历史与故障排查

> 核对日期：2026-12-08。`/request/query` 与 `/request/history` **只接受账户级开发者 Token**（控制台「凭证管理」），**不接受 App Key 或模板编码**。

## 1. 查询发送状态（`/request/query`）

官方文档：[查询发送状态](https://push.spug.cc/guide/request/query)

```text
POST https://push.spug.cc/request/query
Content-Type: application/json
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `token` | string | 是 | 账户开发者 Token |
| `request_id` | string | 是 | `/send`、`/xsend`、`/sms`、`/mail` 成功返回的请求 ID |

### 响应与状态值

```json
{
  "code": 200,
  "msg": "查询成功",
  "data": [
    {"target": "138****0000", "type": "短信", "fee": 1, "status": "2", "reason": ""}
  ]
}
```

- `data` 是数组（单次请求可能发往多通道或多接收人），业务应逐条处理。
- `fee`（number）为计费数量，不是人民币金额；`status` 为**字符串**（`"0"`–`"4"`）。

| `status` | 含义 | 处理建议 |
| --- | --- | --- |
| `"0"` | 待发送 | 已入队，间隔后再查 |
| `"1"` | 发送中 | 已提交至通道服务商，间隔后再查 |
| `"2"` | 成功 | 通道已返回成功（邮件仍可能进垃圾箱） |
| `"3"` | 失败 | 查看 `reason` 修正后再发 |
| `"4"` | 审核中 | 等待平台审核，勿立即重复提交 |

### 常见错误码与建议

- `400` 缺少 `token` 或 `request_id`；`403` Token 无效或账户暂停；`404` 记录不存在或已过期；`429` IP 限流（连续提交无效 Token 会触发限流）。
- 不确定是否已受理时先查原 `request_id`，勿直接重发；日志只记 `request_id`、时间和脱敏目标，绝不输出完整 Token。

## 2. 查询发送历史（`/request/history`）

官方文档：[查询发送历史](https://push.spug.cc/guide/request/history)

分页查询最近 **30 个自然日** 内的**短信与邮件**明细（不返回语音、公众号和群机器人记录；全通道明细在控制台「发送记录」查看）。

```text
POST https://push.spug.cc/request/history
Content-Type: application/json
```

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `token` | string | 是 | 账户开发者 Token |
| `type` | string | 否 | `sms` 或 `mail`；不传则两类都查 |
| `start_date` | string | 否 | 开始日期，`YYYY-MM-DD` |
| `end_date` | string | 否 | 结束日期，`YYYY-MM-DD`（不晚于今天，不早于 `start_date`） |
| `page` | number | 否 | 页码，默认 `1`，必须 `> 0` |
| `page_size` | number | 否 | 每页数量，默认 `20`，范围 `1`–`100` |

- 不传日期默认查包含今天在内的最近 30 个自然日；`data.records` 按 `created_at` **从新到旧**返回，包含 `request_id`、脱敏 `target`、`type`/`type_alias`、`fee`、`status`/`status_alias`、`reason`、`created_at`。
- 常见 `400` 错误：缺少 `token`、`type` 非法、日期格式错、超出最近 30 天、`page <= 0`、`page_size` 越界；另含 `403` 与 `429`。
- 同步建议：固定筛选与 `page_size` 从第 1 页翻页，按 `total` 判尾；定时同步保留少量日期重叠并按 `request_id` + `target` 去重；查单次请求状态优先用 `/request/query`。

## 3. 故障排查顺序

官方文档：[故障排查](https://push.spug.cc/guide/troubleshooting)

1. 先查控制台「调试日志」，依次核对请求参数、接口返回 `code/msg` 与各通道推送结果。
2. 常见拒发原因：
   - `/sms`：出口 IP 不在白名单、模板编码或 `number` 缺失、手机号格式错、未实名认证、频率超限、短信余额不足、内容审核失败。
   - `/mail`：出口 IP 不在白名单、邮箱格式错或超 10 个、`scene`/`code`/`minute` 缺失、收件地址退订/无效、余额不足。
   - `/send`：未匹配接收对象、模板处于沉默期、变量映射失败、命中短信/语音验证码时 IP 不在白名单。
   - `/xsend`：默认渠道未配或为不支持的短信、App Key 未授权该通道、`channel` 与 `targets` 混传。
3. 语音收不到看 [语音消息收不到？](https://push.spug.cc/guide/voice/troubleshooting)；APP 收不到看 [Spug APP 排查](https://push.spug.cc/guide/channels/app)。

## 官方来源

- [查询发送状态](https://push.spug.cc/guide/request/query)
- [查询发送历史](https://push.spug.cc/guide/request/history)
- [故障排查](https://push.spug.cc/guide/troubleshooting)
- [语音消息收不到？](https://push.spug.cc/guide/voice/troubleshooting)
- [常见问题](https://push.spug.cc/faq)
