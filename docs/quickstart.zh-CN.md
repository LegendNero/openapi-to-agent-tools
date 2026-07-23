# 快速开始

[English quickstart](quickstart.md) · README：[EN](../README.md) / [中文](../README.zh-CN.md)

## 前置条件

- 已发布的 `o2t` 二进制，或 Go 1.22+（从源码编译）

## 安装二进制（macOS 双芯片）

```bash
# 自动识别芯片（arm64 / x86_64）
curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash
o2t version
```

| Mac 芯片 | 产物 |
|----------|------|
| Apple Silicon | `*_darwin_arm64.tar.gz` |
| Intel | `*_darwin_amd64.tar.gz` |

## 从源码构建

```bash
make build
./bin/o2t version
```

## 导入 → lint → 导出

```bash
./bin/o2t import --spec examples/petstore/openapi.yaml --out /tmp/tools
./bin/o2t lint /tmp/tools
./bin/o2t export --in /tmp/tools --format openai --out /tmp/openai
```

查看结果：

```bash
ls /tmp/tools
cat /tmp/tools/_manifest.json
head -n 40 /tmp/openai/tools.json
```

## CI 门禁

```bash
./bin/o2t lint /tmp/tools --fail-on warning
# 存在 warning 时退出码 3
```

## 离线

本地文件路径的 import / lint / export **不需要网络**。远程 `--spec https://...` 可选，并有大小限制（默认 10MB）。
