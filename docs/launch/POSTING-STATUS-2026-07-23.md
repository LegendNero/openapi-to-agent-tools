# Posting status — 2026-07-23

## Preflight: PASS

See [PREFLIGHT-2026-07-23.md](./PREFLIGHT-2026-07-23.md).

## Auto-posted (GitHub, with auth)

| Channel | Result | Link |
|---------|--------|------|
| Discussions · Announcements | ✅ | https://github.com/LegendNero/openapi-to-agent-tools/discussions/3 |
| Launch checklist Issue | ✅ | https://github.com/LegendNero/openapi-to-agent-tools/issues/4 |
| Public Gist (terminal proof) | ✅ | https://gist.github.com/LegendNero/1399d64cc39e72639b291446697290dd |

## Could NOT auto-post (need your login; bot protection)

| Channel | Blocker |
|---------|---------|
| Hacker News | Not logged in (`Sorry.` on /submit) |
| Reddit | Network security block on automated browser |
| X / LinkedIn | No API tokens / session in this environment |
| V2EX / 掘金 / 即刻 | No account session |

**This is expected.** Third-party social sites block headless automation and require interactive login + often 2FA / captcha.

## One-click assist (your Mac, after you log in)

```bash
cd tools/openapi-to-agent-tools   # monorepo
# or: clone public repo
./scripts/open-launch-post.sh hn       # copies body + opens HN submit
./scripts/open-launch-post.sh reddit
./scripts/open-launch-post.sh x
./scripts/open-launch-post.sh linkedin
./scripts/open-launch-post.sh v2ex
./scripts/open-launch-post.sh juejin
./scripts/open-launch-post.sh jike
```

Then: **Cmd+V** paste → review → Submit. Stay logged in in your normal browser first.

## Ready-made copy

- [posts/01-show-hn.md](./posts/01-show-hn.md)
- [posts/02-reddit.md](./posts/02-reddit.md)
- [posts/03-x-linkedin.md](./posts/03-x-linkedin.md)
- [posts/04-zh-channels.md](./posts/04-zh-channels.md)

## Terminal proof for attachments

Gist: https://gist.github.com/LegendNero/1399d64cc39e72639b291446697290dd  
Local: `/tmp/o2t-preflight/shots/`
