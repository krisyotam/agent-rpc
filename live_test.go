package main

import (
	"github.com/jezek/xgb/xproto"
	"os"
	"testing"
)

// Optional, read-only integration test. Does not connect to Discord.
func TestX11(t *testing.T) {
	if os.Getenv("AGENT_RPC_TEST_X11") != "1" {
		t.Skip("requires a live X11 desktop")
	}
	s, err := openScreen()
	if err != nil {
		t.Fatal(err)
	}
	defer s.c.Close()
	defer s.terminal.close()
	o := s.scan()
	t.Logf("open=%v focused=%s", o.open, o.focus)
	for ids := s.property(s.root, s.clients); len(ids) >= 4; ids = ids[4:] {
		w := xproto.Window(first(ids))
		inst, class := s.class(w)
		if class != "tabbed" && inst != "st-rs" {
			continue
		}
		a, _ := s.terminalJob(w, inst, class)
		if s.terminal.pid != 0 {
			t.Logf("st-rs viewed panes=%d selected=%q", len(s.terminal.shells), a)
		}
	}
}
