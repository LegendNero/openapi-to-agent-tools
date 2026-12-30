# openapi-to-agent-tools（`o2t`）

[English](README.md) | [**简体中文**](README.zh-CN.md)

**把 OpenAPI 3.x 一键转成 Agent 可用工具定义，并附带风险等级、副作用、确认策略等治理字段。**

[![CI](https://github.com/LegendNero/openapi-to-agent-tools/actions/workflows/ci.yml/badge.svg)](https://github.com/LegendNero/openapi-to-agent-tools/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/LegendNero/openapi-to-agent-tools?include_prereleases)](https://github.com/LegendNero/openapi-to-agent-tools/releases)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Go Report](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go)](https://go.dev/)

多数 OpenAPI→工具转换器只生成 `name` + `JSON Schema`。  
**o2t** 还会草稿 **治理字段**（`risk_level`、`side_effect`、`idempotency`、`confirmation`），**写明推断原因**，并对劣质企业 Spec 做 **lint**，方便安全接入 Agent / MCP / OpenAI function。

> 默认离线 · 无需登录 · 无埋点 · Apache-2.0

## 30 秒演示

```bash
# 一键安装（自动识别 macOS Intel / Apple Silicon、Linux、Windows）
curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash

o2t import --spec ./examples/petstore/openapi.yaml --out ./tools
o2t lint ./tools
o2t export --in ./tools --format openai --out ./export
```

```text
Imported OpenAPI: Petstore (3.0.3)
Generated: 5 tools → ./tools
Risk: 2 low · 2 medium · 1 high · 0 critical
Next: o2t lint ./tools && o2t export --in ./tools --format openai --out ./export
Tip: 1 high/critical tools — review confirmation & permissions before Agent use.
```

高风险写操作示例（支付 / 管理接口）：

```bash
o2t import --spec ./examples/payments-write/openapi.yaml --out ./tools-pay
o2t lint ./tools-pay
# → high/critical + confirmation=required 草稿
```

「烂 Spec」示例（展示 lint 价值）：

```bash
o2t import --spec ./examples/messy-spec/openapi.yaml --out ./tools-messy
o2t lint ./tools-messy --format json
# → MISSING_DESCRIPTION、WEAK_SCHEMA、EMPTY_OUTPUT_SCHEMA …
```

## 为什么不只是又一个 OpenAPI→MCP 生成器？

| | 常见转换器 | **o2t** |
|--|-----------|--------|
| 输出 | name + parameters | ToolDraft + 治理字段 + 来源溯源 |
| 写操作 / 风险 | 通常忽略 | `risk_level`、`side_effect`、`confirmation` |
| 可解释性 | 黑盒 | `annotations.governance_reasons` |
| 质量门禁 | 无 | `o2t lint` + CI 可用的 `--fail-on` |
| 目标格式 | 往往单一 | platform · openai · langchain · mcp |
| 隐私 | 不一 | 离线、无默认埋点 |

## 安装

### macOS（Intel + Apple Silicon 双芯片）

Release 分别为两种芯片提供独立产物：

| 芯片 | `uname -m` | 下载包 |
|------|------------|--------|
| **Apple Silicon**（M1/M2/M3/M4…） | `arm64` | `o2t_*_darwin_arm64.tar.gz` |
| **Intel** | `x86_64` | `o2t_*_darwin_amd64.tar.gz` |

**推荐：自动识别芯片并安装**

```bash
curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash
# 指定安装目录：
curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash -s -- -b /usr/local/bin
```

**手动下载**

```bash
# Apple Silicon
curl -fsSL -o o2t.tgz -L \
  https://github.com/LegendNero/openapi-to-agent-tools/releases/latest/download/o2t_0.1.0_darwin_arm64.tar.gz
tar -xzf o2t.tgz && sudo mv o2t /usr/local/bin/ && o2t version

# Intel Mac
curl -fsSL -o o2t.tgz -L \
  https://github.com/LegendNero/openapi-to-agent-tools/releases/latest/download/o2t_0.1.0_darwin_amd64.tar.gz
tar -xzf o2t.tgz && sudo mv o2t /usr/local/bin/ && o2t version
```

自检：

```bash
uname -m          # arm64 → Apple Silicon；x86_64 → Intel
file $(which o2t) # 架构应与本机一致
```

> 若出现 `bad CPU type in executable`，说明下错了架构包，请用安装脚本或换上表中对应文件。

### Linux / Windows

| 平台 | 产物 |
|------|------|
| Linux | `o2t_*_linux_amd64.tar.gz`、`o2t_*_linux_arm64.tar.gz` |
| Windows | `o2t_*_windows_amd64.zip` |

全部版本见 [Releases](https://github.com/LegendNero/openapi-to-agent-tools/releases)。

### 从源码安装（Go 1.22+）

```bash
go install github.com/legendnero/openapi-to-agent-tools/cmd/o2t@v0.1.0
# 或
git clone https://github.com/LegendNero/openapi-to-agent-tools.git
cd openapi-to-agent-tools
make build && ./bin/o2t version
```

`go install` 会按**当前机器原生架构**编译（自动适配两种 Mac 芯片）。

## 你会得到什么

每个 OpenAPI operation 生成一份 `ToolDraft`（`apiVersion: agent.tools/v1`）：

```yaml
apiVersion: agent.tools/v1
kind: ToolDraft
metadata:
  name: delete.pet
  source:
    method: DELETE
    path: /pets/{petId}
    spec_hash: sha256:...
spec:
  description: Permanently remove a pet.
  risk_level: high
  side_effect: delete
  idempotency: idempotent
  confirmation: required
  input_schema: { type: object, properties: { petId: { type: string } }, required: [petId] }
  annotations:
    governance_reasons:
      - method DELETE → delete/high/required
```

契约见：[SPEC.md](SPEC.md)。

## CLI

```text
o2t version
o2t doctor
o2t import --spec <file|url> --out <dir> [--format yaml|json] [--include-deprecated]
o2t lint <tools-dir|file> [--format text|json] [--fail-on warning|error] [--check-operation-id]
o2t export --in <dir> --format platform|openai|langchain|mcp --out <dir>
```

| 退出码 | 含义 |
|------:|------|
| 0 | 成功 |
| 1 | 通用错误 |
| 2 | Spec 解析/加载失败 |
| 3 | lint 达到 `--fail-on` 阈值 |
| 4 | 导出失败 |

关闭提示：`--no-tips` 或环境变量 `O2T_NO_TIPS=1`。  
可选升级链接：`O2T_UPGRADE_URL=https://your-product.example`。

## 示例

| 路径 | 用途 |
|------|------|
| `examples/petstore` | 标准 OpenAPI 3.0 友好示例 |
| `examples/petstore31` | OpenAPI 3.1 JSON |
| `examples/payments-write` | POST/DELETE + payment/admin 关键词 |
| `examples/messy-spec` | 缺描述 / 弱类型 |

## 文档

- [Quickstart（英文）](docs/quickstart.md)
- [快速开始（中文）](docs/quickstart.zh-CN.md)
- [Tool definition](docs/tool-definition.md)
- [Export formats](docs/export-formats.md)
- [SPEC](SPEC.md)
- [Roadmap](ROADMAP.md)
- [English README](README.md)

## 开源与商业（Open Core）

本 CLI 是开源尖刀：**转换 + lint + 导出**。

**不在 OSS 范围**：多租户发布审批、预算硬熔断、SSO、企业网关、FinOps 控制面。  
`o2t push` 在 v0.1 会明确提示「未启用」。

若你需要公司级的 **可治理、可预算、可审计** 的 Agent 工具目录，可从本工具起步，再升级到控制面——本地工作流不会被绑架。

## v0.1 明确不做

- 对生产 API 默认写试调用
- GraphQL / gRPC 导入
- 必须登录才能生成
- 默认埋点

## 贡献

见 [CONTRIBUTING.md](CONTRIBUTING.md)。安全披露见 [SECURITY.md](SECURITY.md)。

## 许可证

Apache-2.0 — 见 [LICENSE](LICENSE)。
