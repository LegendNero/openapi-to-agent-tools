# Quickstart

[English](quickstart.md) · README: [EN](../README.md) / [中文](../README.zh-CN.md)

## Prerequisites

- A released `o2t` binary, or Go 1.22+ to build from source

## Install binary (macOS Intel + Apple Silicon)

```bash
# auto-detect chip (arm64 / x86_64)
curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash
o2t version
```

| Mac chip | Asset |
|----------|--------|
| Apple Silicon | `*_darwin_arm64.tar.gz` |
| Intel | `*_darwin_amd64.tar.gz` |

## Build from source

```bash
make build
./bin/o2t version
```

## Import → lint → export

```bash
./bin/o2t import --spec examples/petstore/openapi.yaml --out /tmp/tools
./bin/o2t lint /tmp/tools
./bin/o2t export --in /tmp/tools --format openai --out /tmp/openai
```

Inspect:

```bash
ls /tmp/tools
cat /tmp/tools/_manifest.json
head -n 40 /tmp/openai/tools.json
```

## CI gate

```bash
./bin/o2t lint /tmp/tools --fail-on warning
# exit 3 if warnings present
```

## Offline

All local file workflows work without network. Remote `--spec https://...` is optional and size-limited (default 10MB).
