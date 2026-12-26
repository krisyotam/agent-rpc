package main

import (
	"path/filepath"
	"strings"
)

type agent string

// Only names in this table and their artwork can become activity text.
const icons = "https://raw.githubusercontent.com/lobehub/lobe-icons/c71762f85b4eb965f369de91a1063cd5cebbd623/packages/static-png/"
const codexIcon = "https://cdn.discordapp.com/app-assets/1522026697908813864/1522431460915544124.png"
const cursorIcon = "https://cdn.discordapp.com/app-icons/1539572948904575087/8cb818978611aaa5e938963d26277bb1.png"

var artwork = map[agent]string{
	"T3 Code":            "https://cdn.discordapp.com/app-assets/1567073248292642889/1567104350621405215.png",
	"Codex":              codexIcon,
	"Codex CLI":          codexIcon,
	"Grok Bot":           icons + "dark/grokbot.png",
	"Grok Build":         icons + "dark/grok.png",
	"Grok Build CLI":     icons + "dark/grok.png",
	"Claude Code":        icons + "light/claudecode-color.png",
	"Claude":             icons + "light/claude-color.png",
	"Cursor":             cursorIcon,
	"Cursor Agent":       cursorIcon,
	"Gemini CLI":         icons + "light/geminicli-color.png",
	"OpenCode":           icons + "dark/opencode.png",
	"Pi":                 icons + "dark/pi.png",
	"Antigravity":        icons + "light/antigravity-color.png",
	"Antigravity CLI":    icons + "light/antigravity-color.png",
	"Hermes Agent":       icons + "dark/hermesagent.png",
	"GitHub Copilot CLI": icons + "dark/githubcopilot.png",
	"Qwen Code":          icons + "light/qwen-color.png",
	"ZCode":              icons + "dark/zai.png",
}

func desktop(instance, class string) agent {
	switch strings.ToLower(class) {
	case "com.t3tools.t3code", "com.t3tools.t3code.dev", "t3code", "t3 code", "t3code-dev":
		return "T3 Code"
	case "codex", "com.openai.codex":
		return "Codex"
	case "chatgpt":
		if strings.HasSuffix(strings.ToLower(instance), "/codex)") {
			return "Codex"
		}
	case "grok-bot", "grok bot", "grokbot", "grokbot-rs", "ai.x.grokbot":
		return "Grok Bot"
	case "grok-build", "grok build", "grokbuild", "ai.x.grokbuild", "com.xai.grokbuild", "grok-build-vscode":
		return "Grok Build"
	case "cursor", "co.anysphere.cursor":
		switch strings.ToLower(instance) {
		case "grok-build", "grokbuild", "grok build":
			return "Grok Build"
		}
		return "Cursor"
	case "claude", "claude-desktop", "claude.ai":
		return "Claude"
	case "claude-code", "claude code":
		return "Claude Code"
	case "opencode", "opencode-desktop", "ai.opencode.desktop":
		return "OpenCode"
	case "antigravity", "google-antigravity":
		return "Antigravity"
	case "zcode":
		return "ZCode"
	}
	return ""
}

func cli(exe string, args []string) agent {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(exe)), ".exe")
	switch name {
	case "node", "nodejs", "bun", "python", "python3":
		// Interpreter launchers can set argv[0] or pass the script after flags.
		for i, arg := range args {
			if i > 0 && strings.HasPrefix(arg, "-") {
				if arg == "-c" || arg == "-e" || arg == "--eval" {
					return ""
				}
				continue
			}
			switch filepath.Base(arg) {
			case "cursor-agent":
				return "Cursor Agent"
			case "codex", "codex.js":
				return "Codex CLI"
			case "claude":
				return "Claude Code"
			case "gemini", "gemini.js":
				return "Gemini CLI"
			case "hermes", "hermes_cli":
				return "Hermes Agent"
			case "pi":
				return "Pi"
			case "opencode":
				return "OpenCode"
			case "qwen":
				return "Qwen Code"
			case "copilot":
				return "GitHub Copilot CLI"
			}
			for pkg, a := range map[string]agent{
				"/cursor-agent/": "Cursor Agent", "/@anthropic-ai/claude-code/": "Claude Code",
				"/pi-coding-agent/": "Pi", "/@google/gemini-cli/": "Gemini CLI",
				"/@github/copilot/": "GitHub Copilot CLI", "/@qwen-code/qwen-code/": "Qwen Code",
			} {
				if strings.Contains(arg, pkg) {
					return a
				}
			}
			if i > 0 {
				break
			}
		}
	case "codex", "codex-cli":
		return "Codex CLI"
	case "claude", "claude-code":
		return "Claude Code"
	case "grok", "gork", "grok-build", "grok-build-cli", "grok-cli":
		return "Grok Build CLI"
	case "opencode", "opencode-cli":
		return "OpenCode"
	case "pi":
		return "Pi"
	case "agy", "antigravity-cli":
		return "Antigravity CLI"
	case "gemini", "gemini-cli":
		return "Gemini CLI"
	case "cursor-agent":
		return "Cursor Agent"
	case "copilot":
		return "GitHub Copilot CLI"
	case "qwen", "qwen-code":
		return "Qwen Code"
	case "hermes", "hermes-agent":
		return "Hermes Agent"
	}
	if strings.HasPrefix(name, "grok-") && len(name) > 5 && name[5] >= '0' && name[5] <= '9' {
		return "Grok Build CLI"
	}
	return ""
}
