package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type proc struct {
	pid, group, tty, foreground int
	start                       string
}

func process(pid int) proc {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return proc{}
	}
	fields := strings.Fields(string(b[strings.LastIndexByte(string(b), ')')+1:]))
	if len(fields) < 20 || fields[0] == "Z" {
		return proc{}
	}
	atoi := func(i int) int { n, _ := strconv.Atoi(fields[i]); return n }
	return proc{pid, atoi(2), atoi(4), atoi(5), fields[19]}
}

func (p proc) active() bool { return p.tty != 0 && p.foreground > 0 && p.group == p.foreground }

func (p proc) agent() agent {
	if !p.active() {
		return ""
	}
	base := fmt.Sprintf("/proc/%d/", p.pid)
	exe, err := os.Readlink(base + "exe")
	if err != nil {
		return ""
	}
	// The local Claude installer can use a version number as the binary name.
	if strings.Contains(exe, "/claude/versions/") {
		exe = "claude"
	}
	if strings.HasPrefix(filepath.Base(exe), "python3.") {
		exe = "python3"
	}
	f, err := os.Open(base + "cmdline")
	if err != nil {
		return ""
	}
	defer f.Close()
	var buf [2048]byte
	n, _ := f.Read(buf[:])
	args := strings.Split(strings.TrimSuffix(string(buf[:n]), "\x00"), "\x00")
	if len(args) > 1 {
		switch args[1] {
		case "app-server", "mcp-server", "acp", "serve", "gateway", "daemon", "exec", "--headless", "--print", "-p":
			return ""
		}
	}
	return cli(exe, args)
}

// A shell gives the controlling terminal to its foreground process group.
// A launcher (node, a shell wrapper) can share that group with the real CLI.
func foreground(shell int) (agent, proc) {
	p := process(shell)
	if p.tty == 0 || p.foreground <= 0 {
		return "", proc{}
	}
	return findJob(p.foreground, p.tty, p.foreground, 4)
}

func findJob(pid, tty, group, depth int) (agent, proc) {
	p := process(pid)
	if p.tty != tty || p.group != group || !p.active() {
		return "", proc{}
	}
	if a := p.agent(); a != "" {
		return a, p
	}
	if depth > 0 {
		for _, child := range children(pid) {
			if a, c := findJob(child, tty, group, depth-1); a != "" {
				return a, c
			}
		}
	}
	return "", proc{}
}

func children(pid int) []int {
	paths, _ := filepath.Glob(fmt.Sprintf("/proc/%d/task/*/children", pid))
	var out []int
	for _, path := range paths {
		data, _ := os.ReadFile(path)
		for _, s := range strings.Fields(string(data)) {
			if child, err := strconv.Atoi(s); err == nil {
				out = append(out, child)
			}
		}
	}
	return out
}
