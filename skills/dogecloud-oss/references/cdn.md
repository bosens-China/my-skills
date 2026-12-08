# 融合 CDN 与域名联动

> 核对日期：2026-12-08。多吉云融合 CDN 与 OSS 共用同一套服务端 `AccessToken` 鉴权（`Authorization: TOKEN <AccessKey>:<hex-hmac-sha1>`，基础域名 `api.dogecloud.com`）。

## 加速域名与测试域名限制

- 配置说明：[配置加速域名](https://docs.dogecloud.com/oss/manual-config-domain)
- 新建 OSS 空间自带的 `.oss.dogecdn.com` 测试域名 **30 天后自动失效且不可恢复**，不支持 CDN 策略配置与 SLA；生产环境必须绑定已通过 ICP 备案的自定义子域名并配置 CNAME 解析。

## 缓存刷新与预热

在 OSS 覆盖或删除同名文件后，边缘节点可能仍命中旧缓存，需提交 CDN 刷新或预热任务：

- [添加刷新预热任务](https://docs.dogecloud.com/cdn/api-refresh-add)：`POST /cdn/refresh/add.json`
  - `rtype`：`url`（刷新 URL）、`path`（刷新目录）、`prefetch`（预热 URL）
  - `urls`：逗号分隔的 URL 列表或 JSON 数组字符串
- [查询刷新预热任务](https://docs.dogecloud.com/cdn/api-refresh-query)
- 控制台说明：[缓存刷新](https://docs.dogecloud.com/cdn/manual-refresh-add)、[缓存预热](https://docs.dogecloud.com/cdn/manual-prefetch-add)

## URL 鉴权（时间戳防盗链）

需要限制私有/限时下载或防盗刷时，在控制台开启 URL 鉴权并在服务端为访问链接签发 `auth_key`（与阿里云 TypeA / 腾讯云 TypeA 一致）：

- 算法文档：[URL 鉴权配置](https://docs.dogecloud.com/cdn/manual-auth-key)
- 格式：`?auth_key={timestamp}-{rand}-{uid}-{md5hash}`
  - `md5hash = md5("{path}-{timestamp}-{rand}-{uid}-{key}")`
  - `path` 为不含 `?` 与查询参数的路径部分（例如 `/test/a.jpg`）；`timestamp` 为失效 Unix 秒级时间戳；`rand` 为 1–100 位字母数字随机串；`uid` 为 `0` 或整型用户 ID。
- 鉴权密钥 `key` 仅保存在服务端环境变量/密钥系统，绝不暴露给客户端。

## HTTPS 证书与域名管理

适合自动续签部署证书或管理加速域名：

- 证书：[获取列表](https://docs.dogecloud.com/cdn/api-cert-list)、[上传证书](https://docs.dogecloud.com/cdn/api-cert-upload)（`POST /cdn/cert/upload.json`，`cert` 须含完整证书链，`private` 为私钥）、[绑定证书](https://docs.dogecloud.com/cdn/api-cert-bind)、[删除证书](https://docs.dogecloud.com/cdn/api-cert-delete)
- 域名：[获取域名列表](https://docs.dogecloud.com/cdn/api-domain-list)、[启用域名](https://docs.dogecloud.com/cdn/api-domain-online)、[停用域名](https://docs.dogecloud.com/cdn/api-domain-offline)
- 停用域名和删除证书属于高影响操作，仅在用户明确授权时执行；绝不在日志或仓库中输出证书私钥。

## CDN 统计与离线日志

- [请求数](https://docs.dogecloud.com/cdn/api-stat-request)
- [流量](https://docs.dogecloud.com/cdn/api-stat-traffic)
- [带宽](https://docs.dogecloud.com/cdn/api-stat-bandwidth)
- [流量命中率](https://docs.dogecloud.com/cdn/api-stat-fluxhitrate)
- [下载离线日志](https://docs.dogecloud.com/cdn/api-log-list)

## CDN 官方文档与 SDK

- 通用规范：[API 使用方法](https://docs.dogecloud.com/cdn/api-introduction)、[验证机制](https://docs.dogecloud.com/cdn/api-access-token)
- 服务端 SDK：[PHP](https://docs.dogecloud.com/cdn/sdk-full-php)、[Python](https://docs.dogecloud.com/cdn/sdk-full-python)、[Node.js](https://docs.dogecloud.com/cdn/sdk-full-nodejs)、[Java](https://docs.dogecloud.com/cdn/sdk-full-java)、[Go](https://docs.dogecloud.com/cdn/sdk-full-go)
