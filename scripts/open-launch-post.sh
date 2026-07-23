#!/usr/bin/env bash
# Open a launch channel and copy the post body to clipboard (macOS).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
POSTS="$ROOT/docs/launch/posts"
pick="${1:-}"
if [[ -z "$pick" ]]; then
  cat <<USAGE
Usage: $0 <hn|reddit|x|linkedin|v2ex|juejin|jike>

Copies the recommended post body to clipboard and opens the compose URL.
USAGE
  exit 1
fi

copy() { printf '%s' "$1" | pbcopy; echo "✓ Copied to clipboard"; }

case "$pick" in
  hn)
    copy "$(sed -n '/^```text$/,/^```$/p' "$POSTS/01-show-hn.md" | sed '1d;$d')"
    open "https://news.ycombinator.com/submit"
    echo "Paste title from 01-show-hn.md, paste body (Cmd+V), submit when ready."
    ;;
  reddit)
    copy "$(sed -n '/^```text$/,/^```$/p' "$POSTS/02-reddit.md" | sed '1d;$d' | head -n 30)"
    open "https://www.reddit.com/r/LocalLLaMA/submit?type=TEXT"
    echo "Paste title + body. Prefer r/LocalLLaMA or r/mcp."
    ;;
  x)
    copy "$(sed -n '/^```text$/,/^```$/p' "$POSTS/03-x-linkedin.md" | sed '1d;$d' | head -n 20)"
    open "https://twitter.com/compose/tweet"
    ;;
  linkedin)
    copy "$(awk '/^## LinkedIn$/,/^```$/' "$POSTS/03-x-linkedin.md" | sed -n '/^```text$/,/^```$/p' | sed '1d;$d')"
    open "https://www.linkedin.com/feed/"
    ;;
  v2ex)
    copy "$(awk '/^## V2EX$/,/^## 掘金/' "$POSTS/04-zh-channels.md" | sed -n '/^```text$/,/^```$/p' | sed '1d;$d')"
    open "https://www.v2ex.com/write"
    ;;
  juejin)
    copy "$(awk '/^## 掘金/,0' "$POSTS/04-zh-channels.md" | sed -n '/^```markdown$/,/^```$/p' | sed '1d;$d')"
    open "https://juejin.cn/editor/drafts/new?v=2"
    ;;
  jike)
    copy "$(awk '/^## 即刻/,/^## V2EX/' "$POSTS/04-zh-channels.md" | sed -n '/^```text$/,/^```$/p' | sed '1d;$d')"
    open "https://web.okjike.com"
    ;;
  *)
    echo "unknown: $pick"; exit 1
    ;;
esac
