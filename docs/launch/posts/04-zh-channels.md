# 中文渠道

## 即刻 / 微信群 / 飞书群（短）

```text
开源了 o2t：OpenAPI 3.x → Agent Tool，自动草稿风险等级/副作用/是否需确认，还带 lint。

导出 OpenAI function / LangChain / MCP
默认离线、无登录、Apache-2.0
Mac M 芯片 + Intel 都有 release

仓库：https://github.com/LegendNero/openapi-to-agent-tools
中文说明：https://github.com/LegendNero/openapi-to-agent-tools/blob/main/README.zh-CN.md

一键安装：
curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash
```

## V2EX

**标题：** [开源] o2t：把 OpenAPI 转成带治理字段的 Agent 工具定义（MCP/OpenAI）

**正文：**

```text
痛点：企业 OpenAPI 丢给 Agent 时，常见转换器只出 name+schema，DELETE/支付接口没有 confirmation，生产很危险。

o2t 做了三件事：
1. import OpenAPI 3.0/3.1 → ToolDraft
2. 自动草稿 risk_level / side_effect / confirmation，并写出推断原因
3. lint 缺描述、弱 schema、写操作；可 --fail-on 进 CI
4. export platform / openai / langchain / mcp

默认离线无埋点，Apache-2.0。Mac Intel + Apple Silicon 都有二进制。

项目：https://github.com/LegendNero/openapi-to-agent-tools
中文 README：https://github.com/LegendNero/openapi-to-agent-tools/blob/main/README.zh-CN.md

欢迎拿自己的 Spec 打脸命名算法和 lint 规则。
```

## 掘金 / 博客园（长文提纲 + 可发正文）

**标题：** 别再只把 OpenAPI 转成 JSON Schema：用 o2t 给 Agent 工具加上风险与确认

**正文：**

```markdown
## 背景
把公司 REST API 暴露给 Agent / MCP 时，很多人直接「OpenAPI → function tools」。这在 demo 很好用，但在生产里：
- DELETE / 支付 / admin 没有 confirmation
- Spec 缺 description，模型乱调工具
- 没有 CI 门禁

## o2t 是什么
开源 CLI（Apache-2.0）：OpenAPI 3.x → Agent ToolDraft，带治理字段和 lint。

仓库：https://github.com/LegendNero/openapi-to-agent-tools

## 30 秒上手
```bash
curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash
o2t import --spec openapi.yaml --out ./tools
o2t lint ./tools
o2t export --in ./tools --format mcp --out ./mcp
```

## 高风险示例
对 `examples/payments-write`，import 后会出现 high/critical，并提示复核 confirmation。

## 和「纯转换器」的差别
| | 常见转换器 | o2t |
|--|--|--|
| 输出 | name+schema | + risk/side_effect/confirmation |
| 质量 | 无 | lint + --fail-on |
| 隐私 | 不一 | 默认离线 |

## 不做的事
不强制登录、不做默认写试调用；企业发布审批/预算属于商业控制面。

## 链接
- GitHub：https://github.com/LegendNero/openapi-to-agent-tools
- 中文 README：https://github.com/LegendNero/openapi-to-agent-tools/blob/main/README.zh-CN.md
- Release：https://github.com/LegendNero/openapi-to-agent-tools/releases/tag/v0.1.0
```

## 知乎（问答向）

**问题标题可搜/可写：** 如何把公司 OpenAPI 安全地暴露给 Agent？

**回答要点：** 同上长文压缩版 + 命令 + 仓库链接。
