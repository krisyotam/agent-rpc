# agent-rpc

One Linux/X11 service for Discord Rich Presence across coding apps and terminals. It shows the app name, logo and elapsed time. No bot token, login hooks or application patches are required.

| Desktop | Terminal |
| --- | --- |
| Codex | Codex CLI |
| T3 Code | Claude Code |
| Grok Bot and Grok Bot RS | Grok Build CLI (`grok` or `gork`) |
| Grok Build | Gemini CLI |
| Claude and Claude Code | Cursor Agent |
| Cursor | Antigravity CLI |
| OpenCode | OpenCode |
| Antigravity | Pi, Hermes Agent |
| ZCode | GitHub Copilot CLI, Qwen Code |

## How it selects a card

Focus a supported desktop window or an interactive CLI in a terminal. The most recently focused agent stays visible when you switch to another tool such as a browser. A timer starts on first selection and survives switching away and back. If the selected app closes, the previous open agent takes over. With no detected apps the service clears its card. If Discord closes, it reconnects when Discord returns.

The service checks focus every 1.5 seconds and spaces updates at least five seconds apart. At startup it prefers T3 Code, then Codex, if another window is focused. CLI sessions must be focused once to qualify. Background app servers do not qualify.

- Detection uses X11 window classes, foreground process groups and local launcher arguments. The ChatGPT window using the Codex profile counts as Codex even during ordinary chats. For editors with the Cursor window class, the executable and product metadata distinguish Grok Build from Cursor.
- For st-rs, the service reads protocol v4 state metadata and skips all text fields. It uses the active tab and focused pane of viewed spaces. When several viewed spaces have different agents and the protocol cannot identify the window, it avoids guessing. Other terminals use foreground process groups and cannot always distinguish multiple tabs or panes. Remote SSH jobs are outside the local process tree.
- Only the fixed names, artwork URLs, playing type and start time are sent in the activity. Discord receives the service PID for local RPC. No project names, terminal output, titles, prompts or command arguments appear on the card. Your Discord activity privacy settings still apply.

## Install

Requires Go 1.23 or later to build, an X11 desktop and Discord desktop with a local IPC socket. Run from the checkout. The supplied user unit defaults to display `:0` and `~/.Xauthority`.

```sh
go test ./...
go build -o "$HOME/.local/bin/agent-rpc" .
systemctl --user enable --now "$PWD/agent-rpc.service"
```

Keep the checkout in place while the service is linked. Check the service with `systemctl --user status agent-rpc`. Stop it and turn off autostart with `systemctl --user disable --now agent-rpc`.

Tests use in-memory RPC connections. For a read-only check against a running X11 desktop, run `AGENT_RPC_TEST_X11=1 go test -v -run '^TestX11$'`. No test publishes a presence.

## Credits

The [Discord RPC protocol](https://docs.discord.com/developers/topics/rpc) carries the activity through a local Unix socket. The public application ID comes from [Agent Discord Presence](https://github.com/LitoMore/agent-discord-presence). Discord resolves external artwork from [Lobe Icons](https://github.com/lobehub/lobe-icons), [Codex RPC](https://github.com/SSHdotCodes/codex-rpc), [T3 Code Discord Presence](https://github.com/arkajyotiadhikary/t3code-discord-presence) and [Discord Coding Status](https://github.com/howznguyen/discord-coding-status). X11 support uses [XGB](https://github.com/jezek/xgb).
