package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"
)

func TestDesktop(t *testing.T) {
	for class, want := range map[string]agent{
		"com.t3tools.T3Code": "T3 Code", "grok-bot": "Grok Bot", "grokbot-rs": "Grok Bot",
		"Grok Build": "Grok Build", "grok-build": "Grok Build", "GrokBuild": "Grok Build",
		"Codex": "Codex", "ZCode": "ZCode", "Cursor": "Cursor", "Brave-browser": "", "ChatGPT": "",
		"Claude": "Claude", "Claude-Code": "Claude Code", "Antigravity": "Antigravity", "OpenCode": "OpenCode",
	} {
		if got := desktop("example", class); got != want {
			t.Errorf("%s: %s", class, got)
		}
	}
	if desktop("grok-build", "Cursor") != "Grok Build" || editorName("/usr/share/grok-build/grok-build") != "Grok Build" {
		t.Error("missed Grok Build with old window class")
	}
	if desktop("chatgpt (/home/example/.config/Codex)", "Chatgpt") != "Codex" {
		t.Error("missing Codex profile")
	}
}

func TestCLI(t *testing.T) {
	for input, want := range map[string]agent{
		"/bin/codex": "Codex CLI", "grok-1.0.116": "Grok Build CLI", "grok": "Grok Build CLI",
		"grok-bot": "", "grok-build": "Grok Build CLI", "claude.exe": "Claude Code",
		"agy": "Antigravity CLI", "opencode": "OpenCode", "node /opt/@google/gemini-cli/bundle/gemini.js": "Gemini CLI",
		"node --use-system-ca /path/cursor-agent/versions/latest/index.js": "Cursor Agent",
		"node /opt/@earendil-works/pi-coding-agent/dist/cli.js":            "Pi",
		"python3 /env/bin/hermes":                                          "Hermes Agent", "node /x/@github/copilot/index.js": "GitHub Copilot CLI",
		"node /x/@qwen-code/qwen-code/cli.js": "Qwen Code", "node unrelated.js codex": "", "sh -c claude": "",
	} {
		args := strings.Fields(input)
		if got := cli(args[0], args); got != want {
			t.Errorf("%s: %s", input, got)
		}
	}
	for _, p := range []proc{{group: 5, foreground: 5}, {tty: 1, group: 3, foreground: 4}} {
		if p.active() {
			t.Fatal("accepted background job")
		}
	}
}

func TestSession(t *testing.T) {
	var s sessions
	step := func(i int64, focus, want agent, start int64, open ...agent) {
		t.Helper()
		o := observation{open: map[agent]bool{}, focus: focus}
		for _, a := range open {
			o.open[a] = true
		}
		if a, b := s.choose(o, time.Unix(i, 0)); a != want || b != start {
			t.Fatalf("got %q %d at %d", a, b, i)
		}
	}
	step(1, "", "T3 Code", 1, "T3 Code", "Codex")
	step(2, "Codex", "Codex", 2, "T3 Code", "Codex")
	step(3, "", "Codex", 2, "T3 Code", "Codex")
	step(4, "", "T3 Code", 1, "T3 Code")
	step(5, "Codex", "Codex", 5, "Codex")
	step(6, "", "", 0)
}

func TestTerminal(t *testing.T) {
	var b bytes.Buffer
	ints := func(nums ...int) {
		for _, n := range nums {
			binary.Write(&b, binary.LittleEndian, uint32(n))
		}
	}
	b.WriteByte(0)
	ints(123, 2)
	for _, viewers := range []int{0, 1} {
		ints(viewers, 0, 0, 0, 2)
		ints(50)
		b.WriteByte(0)
		ints(9, 9)
		ints(51)
		b.WriteByte(1)
		ints(0)
		b.WriteByte(0)
		ints(1)
		b.WriteByte(0)
		ints(2)
		ints(1+viewers, 1, viewers)
		b.WriteByte(0)
	}
	ints(0, 3, 1, 0, 0, 1234, 2, 0, 0, 5678, 9, 0, 0, 9876)
	shells, err := panes(b.Bytes(), 123)
	if err != nil || len(shells) != 1 || shells[0] != 5678 {
		t.Fatalf("%v %v", shells, err)
	}
	for i := 0; i < b.Len(); i++ {
		if _, err := panes(b.Bytes()[:i], 123); err == nil {
			t.Fatal("accepted truncated packet")
		}
	}
}

func TestCards(t *testing.T) {
	for a := range artwork {
		c := activity(a, 123)
		if c.Name != a || c.Assets.Text != a || !strings.HasPrefix(c.Assets.Image, "https://") || c.Timestamps.Start != 123 {
			t.Error(a)
		}
	}
	if activity("private thread title", 1) != nil {
		t.Error("unknown activity allowed")
	}
}

func TestDiscord(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	server.SetDeadline(time.Now().Add(2 * time.Second))
	go func() {
		defer server.Close()
		op, _, err := readFrame(server)
		if op != 0 || err != nil {
			return
		}
		send(server, 1, []byte(`{"evt":"READY"}`))
		for i := 0; i < 3; i++ {
			op, b, err := readFrame(server)
			var q struct {
				Cmd, Nonce string
				Args       struct{ Activity *card }
			}
			if err != nil || op != 1 || json.Unmarshal(b, &q) != nil || q.Cmd != "SET_ACTIVITY" {
				return
			}
			if i == 0 {
				send(server, 3, []byte("hi"))
				op, ping, err := readFrame(server)
				if err != nil || op != 4 || string(ping) != "hi" {
					return
				}
			}
			if i == 2 && q.Args.Activity != nil {
				return
			}
			reply, _ := json.Marshal(map[string]any{"cmd": q.Cmd, "nonce": q.Nonce, "data": q.Args.Activity})
			send(server, 1, reply)
		}
	}()
	d, err := handshake(client)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []agent{"Grok Build CLI", "Claude Code", ""} {
		if err := d.set(activity(a, 1)); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := <-d.replies; ok {
		t.Fatal("missed disconnect")
	}
}
