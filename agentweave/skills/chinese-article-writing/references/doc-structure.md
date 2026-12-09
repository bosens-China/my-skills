# 文档体系与命名

编写整套产品手册、开发文档或知识库时按需参考。

## 软件手册标准结构

- **简介（Introduction）**：[必备] [文件] 扼要说明产品定位与文档用途
- **快速上手（Getting Started）**：[可选] [文件] 最短路径跑通核心功能
- **入门篇（Basics）**：[必备] [目录] 初级使用教程
  - **环境准备（Prerequisite）**：[必备] [文件] 运行前置条件
  - **安装（Installation）**：[可选] [文件] 安装方式
  - **设置（Configuration）**：[必备] [文件] 核心配置
- **进阶篇（Advanced）**：[可选] [目录] 中高级使用与定制开发
- **API（Reference）**：[可选] [目录/文件] 接口与参数参考
- **FAQ**：[可选] [文件] 常见问题解答
- **附录（Appendix）**：[可选] [目录] 辅助参考
  - **Glossary**（名词解释）、**Recipes**（最佳实践）、**Troubleshooting**（故障处理）、**Changelog**（版本说明）、**Feedback**（反馈方式）

## 文档文件命名

- 仅使用半角小写字母、数字和连字符 `-`，**不含空格、中文和全角字符**（如 `advanced-usage.md`，避免 `advanced_usage.md`、`TroubleShooting.md` 或 `名词解释.md`）。
- 顶层约定说明文件保持大写，如 `README.md`、`LICENSE`、`CHANGELOG.md`。
