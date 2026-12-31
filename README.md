# cc-statusline

A status line for Claude Code, written in Go. It shows your cache hit rate, usage limits with reset times, and context usage.

**Claude**

![Status line in a Claude session](assets/claude.png)

**OpenCode Go**

![Status line in an OpenCode Go session](assets/opencode.png)

## Installation

<details>
<summary>Go</summary>

Requires Go 1.27 or later.

```sh
go install github.com/MuhamedUsman/cc-statusline@latest
```

Installs to `~/go/bin/cc-statusline` by default (`cc-statusline.exe` on Windows).

</details>

<details>
<summary>Linux and macOS</summary>

```sh
curl -fsSL https://raw.githubusercontent.com/MuhamedUsman/cc-statusline/main/install.sh | sh
```

Installs to `~/.local/bin/cc-statusline`. Set `INSTALL_DIR` to change the directory:

```sh
curl -fsSL https://raw.githubusercontent.com/MuhamedUsman/cc-statusline/main/install.sh | INSTALL_DIR="$HOME/bin" sh
```

</details>

<details>
<summary>Windows</summary>

Run in PowerShell:

```powershell
irm https://raw.githubusercontent.com/MuhamedUsman/cc-statusline/main/install.ps1 | iex
```

Installs to `%LOCALAPPDATA%\Programs\cc-statusline\cc-statusline.exe`. Set `$env:INSTALL_DIR` first to change the directory.

</details>

You can also download a binary from [Releases](https://github.com/MuhamedUsman/cc-statusline/releases).

## Setup

Add this to `~/.claude/settings.json`, with the path from your install:

```json
{
  "statusLine": {
    "type": "command",
    "command": "~/.local/bin/cc-statusline",
    "refreshInterval": 10
  }
}
```

On Windows, use forward slashes in the path. The install scripts print the exact setting to copy.

### OpenCode Go

The status line switches to your OpenCode Go limits when Claude Code runs with these variables set:

```sh
export ANTHROPIC_BASE_URL="https://opencode.ai/inference/go/anthropic"
export OPENCODE_API_KEY="your-key"
```

## FAQ

<details>
<summary>Why does the <code>NOTICE</code> stay, or <code>CACHE</code> never appear?</summary>

Your Claude Code is probably too old. Run `claude update`, then restart it. All sections need version 2.1.251 or later.

In a new session, both are normal until the first reply. `CACHE` is never shown for OpenCode Go.

</details>

<details>
<summary>What does each label mean?</summary>

| Label | Percentage | In brackets |
| --- | --- | --- |
| `CACHE` | Input tokens read from the prompt cache this session | When the cache expires |
| `SESSION` | 5-hour limit used | When it resets |
| `WEEK` | Weekly limit used | When it resets |
| `MONTH` | Monthly limit used, OpenCode Go only | When it resets |
| Right side, no label | Context used | Tokens in context |

</details>

<details>
<summary>Why is the bracket sometimes a time, a day or a date?</summary>

It depends on how far away the moment is, in your local time zone:

| Time left | Shown as |
| --- | --- |
| Up to 24 hours | `6:40AM` |
| Up to 7 days | `SUN` |
| More than 7 days | `14-JAN` |

So `WEEK` shows a day at first, then a clock time on its last day.

</details>

<details>
<summary>Why does the CACHE time keep moving?</summary>

Each reply that uses the cache renews it, so the expiry moves forward as you work. The limit resets don't move with each reply.

</details>

<details>
<summary>What does <code>CACHE: COLD</code> mean?</summary>

The cache has expired. Your next prompt is processed without it, which uses more of your limits. After the reply, the hit rate and a new expiry time appear.

The brackets show when it expired, like `COLD (9:00PM)`. To see how much went cold, look at the context count on the right: that's roughly what the next prompt will cache again. Claude Code can also show it near the prompt, like `~63k uncached`.

Right after `/compact` it shows `COLD (COMPACT)`, and after Claude Code clears old tool results it shows `COLD (TOOL-PRUNED)`. In both cases, the amount isn't known until the next reply.

</details>

<details>
<summary>What is the context percentage measured against?</summary>

Your auto-compact window, or the model's full context window if auto-compact is off. It can therefore be higher than the token count suggests. Both numbers are from the last reply.

</details>

<details>
<summary>What do the colors mean?</summary>

| Color | Limits and context | Cache |
| --- | --- | --- |
| Green | Below 25% | Above 75% |
| Yellow | 25% to 50% | 50% to 75% |
| Orange | 50% to 75% | 25% to 50% |
| Red | 75% and above | 25% and below |

</details>

<details>
<summary>Why are some sections missing?</summary>

- Claude Code reports usage only after the first reply in a session.
- `SESSION` and `WEEK` need a Claude subscription or OpenCode Go. They don't appear with a Claude API key.
- `CACHE` is not shown for OpenCode Go.
- The context is hidden while Claude Code reports it as zero, like in a new session, after `/compact` or after rewinding the whole conversation. It comes back with the next reply. With OpenCode Go, it can also disappear while a reply is running.

</details>

<details>
<summary>Why is the status line blank in an OpenCode Go session?</summary>

The OpenCode API could not be reached. The line returns on the next update that succeeds. A bad key or missing subscription shows as `ERROR` instead.

</details>

## Alternatives

- [ccstatusline](https://github.com/sirmalloc/ccstatusline)
- [statusline.sh](https://statusline.sh/) (Freemium)
