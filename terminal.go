package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"time"
)

// st-rs protocol v4. Hello alone subscribes to state metadata. Never request
// a View, terminal output or a snapshot. Skip all length-prefixed strings.
type stateReader struct {
	b   []byte
	bad bool
}

func (s *stateReader) take(n int) []byte {
	if n < 0 || n > len(s.b) {
		s.bad = true
		return nil
	}
	b := s.b[:n]
	s.b = s.b[n:]
	return b
}
func (s *stateReader) u32() int {
	b := s.take(4)
	if b == nil {
		return 0
	}
	return int(binary.LittleEndian.Uint32(b))
}
func (s *stateReader) count() int {
	n := s.u32()
	if n > len(s.b) {
		s.bad = true
		return 0
	}
	return n
}
func (s *stateReader) skip() { s.take(s.u32()) }

// Layout is a preorder binary tree. Each tag has a 4-byte pane ID or split ratio.
func (s *stateReader) layout() {
	for nodes := 1; nodes > 0 && !s.bad; nodes-- {
		b := s.take(5)
		if b == nil || b[0] > 2 {
			s.bad = true
			return
		}
		if b[0] != 0 {
			nodes += 2
		}
	}
}

func panes(b []byte, pid int) ([]int, error) {
	s := stateReader{b: b}
	if len(b) < 9 || s.take(1)[0] != 0 || s.u32() != pid {
		return nil, errors.New("unexpected st-rs state")
	}
	focused := map[int]bool{}
	for range s.count() {
		s.u32()
		s.skip()
		s.skip()
		s.skip()
		tabs := make([]int, s.count())
		for i := range tabs {
			s.u32()
			s.layout()
			tabs[i] = s.u32()
		}
		index, viewers := s.u32(), s.u32()
		s.take(1)
		if viewers > 0 && index < len(tabs) {
			focused[tabs[index]] = true
		}
	}
	for range s.count() {
		s.skip()
	}
	var shells []int
	for range s.count() {
		id := s.u32()
		s.skip()
		s.skip()
		shell := s.u32()
		if focused[id] && shell > 0 {
			shells = append(shells, shell)
		}
	}
	if s.bad || len(s.b) != 0 {
		return nil, errors.New("invalid st-rs state")
	}
	return shells, nil
}

type observer struct {
	pid     int
	conn    net.Conn
	updates chan []int
	shells  []int
}

func (o *observer) close() {
	if o.conn != nil {
		o.conn.Close()
	}
	*o = observer{}
}

func observe(c net.Conn, pid int, updates chan []int) {
	defer close(updates)
	defer c.Close()
	for {
		var size uint32
		if binary.Read(c, binary.LittleEndian, &size) != nil || size > 4<<20 {
			return
		}
		b := make([]byte, size)
		if _, err := io.ReadFull(c, b); err != nil {
			return
		}
		pids, err := panes(b, pid)
		if err != nil {
			return
		}
		select {
		case <-updates:
		default:
		}
		updates <- pids
	}
}

func (o *observer) viewed(pid int) []int {
	if o.pid != pid {
		o.close()
		path := filepath.Join(runtimeDir, "st-rs", fmt.Sprintf("%d.sock", pid))
		conn, err := net.DialTimeout("unix", path, 200*time.Millisecond)
		if err != nil {
			return nil
		}
		if _, err = conn.Write([]byte{5, 0, 0, 0, 0, 4, 0, 0, 0}); err != nil {
			conn.Close()
			return nil
		}
		o.pid = pid
		o.conn = conn
		o.updates = make(chan []int, 1)
		go observe(conn, pid, o.updates)
		select {
		case o.shells = <-o.updates:
		case <-time.After(200 * time.Millisecond):
			o.close()
			return nil
		}
	}
	select {
	case shells, ok := <-o.updates:
		if !ok {
			o.close()
			return nil
		}
		o.shells = shells
	default:
	}
	return o.shells
}

func (o *observer) job(class string, pid int) (agent, proc) {
	var shells []int
	if class == "st-rs" {
		shells = o.viewed(pid)
	} else {
		o.close()
		shells = children(pid)
	}
	var found agent
	var job proc
	for _, shell := range shells {
		a, p := foreground(shell)
		if a == "" {
			continue
		}
		if found != "" && found != a {
			return "", proc{}
		}
		found, job = a, p
	}
	return found, job
}
