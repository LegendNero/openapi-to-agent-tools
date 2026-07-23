# Quickstart

## Prerequisites

- Go 1.22+ (to build from source), or a released `o2t` binary

## Build

```bash
cd tools/openapi-to-agent-tools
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
