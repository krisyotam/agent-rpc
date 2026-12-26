# agent-rpc

**Discord Rich Presence for coding agents on Linux and X11.** One Go process follows the desktop app or terminal agent you focus. Your Discord profile shows its name, icon and elapsed time. Prompts, project names, branches and file paths stay off the card.

For example, start in **T3 Code**, switch to **Claude Code** in a terminal, then open a browser to check the documentation. Discord keeps showing Claude Code while you read. Switch back to T3 Code and its original timer resumes. You can run the service without agent plugins, shell hooks, a Discord bot or an API key.

[Installation](#installation) · [Supported agents](#supported-agents) · [Activity selection](#activity-selection) · [Privacy](#privacy) · [Troubleshooting](#troubleshooting) · [Development](#development)

## Installation

You need a Linux desktop running X11, a window manager that exposes the active window and client list, and the Discord desktop client running as the same user. The browser version of Discord does not provide the local RPC socket. Building from source requires Git and Go 1.23 or newer.

### Build and try it

```sh
git clone https://github.com/krisyotam/agent-rpc.git
cd agent-rpc
go test ./...
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/agent-rpc" .
"$HOME/.local/bin/agent-rpc"
```

Leave the command running and focus a supported app for a few seconds. A log line such as `Discord confirmed T3 Code` means the desktop client acknowledged the name and artwork. Check your profile to see the activity. Discord's activity privacy settings control who can see it.

Press **Ctrl+C** to clear the card and exit before starting the background service.

### Start at login with systemd

From the checkout, run the following commands as your desktop user.

```sh
systemctl --user enable --now "$PWD/agent-rpc.service"
systemctl --user status agent-rpc
```

The [user unit](agent-rpc.service) runs `~/.local/bin/agent-rpc` and links to the service file in this checkout. Keep the checkout in place. If you use a different session manager, add the binary to its startup commands instead.

The unit assumes `DISPLAY=:0` and `XAUTHORITY=$HOME/.Xauthority`. If the foreground command works but the service cannot open the display, compare these defaults with your graphical session.

```sh
printf 'DISPLAY=%s\nXAUTHORITY=%s\n' "$DISPLAY" "$XAUTHORITY"
systemctl --user edit agent-rpc
```

In the editor, override only the values that differ. For example, a session on display `:1` with the default authority file needs just these lines.

```ini
[Service]
Environment=DISPLAY=:1
```

Save the override and run `systemctl --user restart agent-rpc`.

## Supported agents

| Agent | Desktop | Terminal |
| --- | --- | --- |
| Codex | Codex and the ChatGPT Codex profile | `codex` appears as **Codex CLI** |
| T3 Code | T3 Code | |
| Claude | Claude and Claude Code | `claude` appears as **Claude Code** |
| Grok Bot | Grok Bot and Grok Bot RS | |
| Grok Build | Grok Build | `grok`, `gork` and versioned Grok binaries appear as **Grok Build CLI** |
| Cursor | Cursor | `cursor-agent` appears as **Cursor Agent** |
| OpenCode | OpenCode | `opencode` |
| Antigravity | Antigravity | `agy` appears as **Antigravity CLI** |
| Gemini CLI | | `gemini` |
| Pi | | `pi` |
| Hermes Agent | | `hermes` or `hermes-agent` |
| GitHub Copilot CLI | | `copilot` |
| Qwen Code | | `qwen` or `qwen-code` |
| ZCode | ZCode | |

These are the detection rules in [agents.go](agents.go). Packaging can change a window class, executable name or launcher path. A ChatGPT window using the Codex profile counts as Codex even during ordinary chats. When an editor retains Cursor's window class, agent-rpc checks the executable and product metadata for the Grok Build name.

### Terminal detection

The service checks the focused terminal's foreground process group. This prevents background Codex servers started by T3 Code from taking over the card. A CLI must be focused at least once before it can appear.

The X11 detector recognizes window classes for st, st-rs, xterm, Alacritty, Kitty, WezTerm, foot, GNOME Terminal, Konsole and Ghostty. It also handles terminals embedded in `tabbed`. Native Wayland windows and agents running on the far end of an SSH connection are outside its view.

For **st-rs**, the service uses protocol v4 to find the active tab and focused pane of each viewed space. Other terminals can share one process across several tabs or windows. If the detector finds different agents and cannot tell which one has focus, it leaves the selection unchanged. A terminal multiplexer can also hide the foreground job.

## Activity selection

1. The service checks X11 focus every 1.5 seconds. A recognized app takes precedence. Switching to an unrelated window keeps the last agent visible.
2. The timer starts when an agent is first selected. It measures elapsed wall time, including time in other windows. Sessions with the same card name share a timer.
3. When an agent closes, the most recently selected agent still available takes over. With no focus history, the service prefers T3 Code, then Codex, then another recognized desktop app. It clears the card when no eligible agent remains.
4. The service waits at least five seconds between card updates. It reconnects automatically when Discord restarts. Restarting agent-rpc resets the timers.

## Privacy

| Where | Data |
| --- | --- |
| Local detection | X11 window classes and process IDs, Linux process groups, executable paths and up to 2 KiB of command-line data for candidate processes. The st-rs parser skips title and directory strings. |
| Discord RPC | A public application ID, the service process ID, a request identifier and the activity. The activity contains the playing type, a fixed agent name, a fixed artwork URL, the image label and a start timestamp. |
| Local logs | Confirmed agent names, timestamps and connection errors. The systemd journal can retain this history. |

The service does not read chat history or terminal output. It builds each card from a fixed [list of names and images](agents.go). Discord resolves the external images. The service communicates over local Unix sockets.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| No card appears | Start Discord desktop, focus a supported agent and inspect `journalctl --user -u agent-rpc -n 30`. The service waits quietly when no Discord socket is available. |
| Discord is running but never connects | Run `ls "${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"/discord-ipc-*`. The service checks sockets numbered 0 through 9. Sandboxed clients may expose their socket in a different directory. |
| The log confirms a card but friends cannot see it | Check Discord's activity sharing settings. A local acknowledgment confirms that the client accepted the card. |
| A desktop app is missing | Run `xprop WM_CLASS _NET_WM_PID`, click the window and compare its class with [agents.go](agents.go). |
| A CLI is missing | Try it in a single local terminal tab without a multiplexer. Check that the interactive agent is in the foreground and that its launcher is recognized. |
| The wrong app persists | Focus the intended app for at least five seconds. Check for another copy of agent-rpc or a separate presence integration publishing at the same time. |

## Update or uninstall

To update a service installation, run these commands from the checkout.

```sh
git pull --ff-only
go test ./...
go build -o "$HOME/.local/bin/agent-rpc" .
systemctl --user daemon-reload
systemctl --user restart agent-rpc
```

To stop the service and turn off automatic startup, run `systemctl --user disable --now agent-rpc`. To uninstall the binary as well, remove `~/.local/bin/agent-rpc`. The checkout is independent of the binary.

## Development

```sh
go test ./...
go vet ./...
AGENT_RPC_TEST_X11=1 go test -count=1 -v -run '^TestX11$'
```

The regular tests cover app detection, foreground jobs, timer transitions, st-rs frames and Discord RPC over an in-memory connection. The optional last command reports what a live X11 session detects. None of these tests publishes a card.

To add an agent, extend the artwork table and the relevant matcher in [agents.go](agents.go). Add cases for the expected launcher and a similar process that should be ignored in [agents_test.go](agents_test.go). For a new desktop-only app, include it in the startup fallback order in [session.go](session.go).

## Credits and license

The service uses [XGB](https://github.com/jezek/xgb) for X11 and the [Discord RPC protocol](https://docs.discord.com/developers/topics/rpc) for Rich Presence. It uses the shared public application ID from [Agent Discord Presence](https://github.com/LitoMore/agent-discord-presence).

Artwork links come from [Lobe Icons](https://github.com/lobehub/lobe-icons), [Codex RPC](https://github.com/SSHdotCodes/codex-rpc), [T3 Code Discord Presence](https://github.com/arkajyotiadhikary/t3code-discord-presence) and [Discord Coding Status](https://github.com/howznguyen/discord-coding-status).

The agent-rpc source is available under the [MIT License](LICENSE). Third-party logos and dependencies retain their respective licenses and trademarks.
