package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// Some rebranded editor versions retain Cursor's X11 class. Check the
// product metadata next to the executable without looking at window titles.
func editorName(path string) agent {
	if strings.Contains(strings.ToLower(filepath.Base(path)), "grok") {
		return "Grok Build"
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "resources", "app", "product.json"))
	if err == nil {
		var product struct{ NameLong, NameShort, ApplicationName string }
		if json.Unmarshal(data, &product) == nil {
			for _, name := range []string{product.NameLong, product.NameShort, product.ApplicationName} {
				if desktop("", name) == "Grok Build" {
					return "Grok Build"
				}
			}
		}
	}
	return "Cursor"
}

type screen struct {
	cursorPID            uint32
	cursorName           agent
	c                    *xgb.Conn
	root                 xproto.Window
	clients, active, pid xproto.Atom
	terminal             observer
}

func openScreen() (*screen, error) {
	c, err := xgb.NewConn()
	if err != nil {
		return nil, err
	}
	s := &screen{c: c, root: xproto.Setup(c).DefaultScreen(c).Root}
	for name, dest := range map[string]*xproto.Atom{"_NET_CLIENT_LIST": &s.clients, "_NET_ACTIVE_WINDOW": &s.active, "_NET_WM_PID": &s.pid} {
		r, err := xproto.InternAtom(c, false, uint16(len(name)), name).Reply()
		if err != nil {
			c.Close()
			return nil, err
		}
		*dest = r.Atom
	}
	return s, nil
}
func (s *screen) property(w xproto.Window, a xproto.Atom) []byte {
	p, err := xproto.GetProperty(s.c, false, w, a, xproto.GetPropertyTypeAny, 0, 8192).Reply()
	if err != nil || p == nil {
		return nil
	}
	return p.Value
}
func first(b []byte) uint32 {
	if len(b) < 4 {
		return 0
	}
	return binary.LittleEndian.Uint32(b)
}
func (s *screen) class(w xproto.Window) (string, string) {
	fields := strings.Split(string(s.property(w, xproto.AtomWmClass)), "\x00")
	if len(fields) < 2 {
		return "", ""
	}
	return strings.ToLower(fields[0]), strings.ToLower(fields[1])
}

func (s *screen) terminalJob(w xproto.Window, instance, class string) (agent, proc) {
	if class == "tabbed" {
		tree, err := xproto.QueryTree(s.c, w).Reply()
		if err != nil || tree == nil {
			return "", proc{}
		}
		// XEmbed children are stacked bottom to top.
		for i := len(tree.Children) - 1; i >= 0; i-- {
			child := tree.Children[i]
			attr, err := xproto.GetWindowAttributes(s.c, child).Reply()
			if err == nil && attr != nil && attr.MapState == xproto.MapStateViewable {
				w = child
				instance, class = s.class(child)
				break
			}
		}
	}
	if instance == "st-rs" {
		class = "st-rs"
	}
	switch class {
	case "st", "st-rs", "xterm", "alacritty", "kitty", "wezterm", "org.wezfurlong.wezterm", "foot", "gnome-terminal-server", "konsole", "com.mitchellh.ghostty":
		if pid := first(s.property(w, s.pid)); pid > 0 {
			return s.terminal.job(class, int(pid))
		}
	}
	s.terminal.close()
	return "", proc{}
}

type observation struct {
	open  map[agent]bool
	focus agent
	job   proc
}

func (s *screen) scan() observation {
	active := xproto.Window(first(s.property(s.root, s.active)))
	o := observation{open: map[agent]bool{}}
	for ids := s.property(s.root, s.clients); len(ids) >= 4; ids = ids[4:] {
		w := xproto.Window(first(ids))
		inst, class := s.class(w)
		a := desktop(inst, class)
		if a == "Cursor" {
			pid := first(s.property(w, s.pid))
			if pid != s.cursorPID {
				s.cursorPID = pid
				if exe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid)); err == nil {
					s.cursorName = editorName(exe)
				} else {
					s.cursorName = "Cursor"
				}
			}
			if pid != 0 {
				a = s.cursorName
			}
		}
		if a != "" {
			o.open[a] = true
		}
		if w == active {
			if a == "" {
				a, o.job = s.terminalJob(w, inst, class)
			} else {
				s.terminal.close()
			}
			o.focus = a
		}
	}
	return o
}
