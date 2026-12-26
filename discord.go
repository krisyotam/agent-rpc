package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Public Agent Presence application. Discord resolves the name and HTTPS
// artwork on each SET_ACTIVITY, so switching clients needs no new login.
const applicationID = "1549160807705870418"

var runtimeDir = os.Getenv("XDG_RUNTIME_DIR")

type card struct {
	Name   agent `json:"name"`
	Type   int   `json:"type"`
	Assets struct {
		Image string `json:"large_image"`
		Text  agent  `json:"large_text"`
	} `json:"assets"`
	Timestamps struct {
		Start int64 `json:"start"`
	} `json:"timestamps"`
}

func activity(a agent, start int64) *card {
	image, ok := artwork[a]
	if !ok {
		return nil
	}
	c := &card{Name: a}
	c.Assets.Image = image
	c.Assets.Text = a
	c.Timestamps.Start = start
	return c
}

func send(w io.Writer, op uint32, b []byte) error {
	packet := make([]byte, 8+len(b))
	binary.LittleEndian.PutUint32(packet, op)
	binary.LittleEndian.PutUint32(packet[4:], uint32(len(b)))
	copy(packet[8:], b)
	_, err := w.Write(packet)
	return err
}
func readFrame(r io.Reader) (uint32, []byte, error) {
	var header [2]uint32
	if err := binary.Read(r, binary.LittleEndian, &header); err != nil {
		return 0, nil, err
	}
	if header[1] > 1<<20 {
		return 0, nil, errors.New("oversize RPC frame")
	}
	b := make([]byte, header[1])
	_, err := io.ReadFull(r, b)
	return header[0], b, err
}

type reply struct {
	Cmd, Evt, Nonce string
	Data            struct {
		Name   agent
		Code   int
		Assets struct {
			Image string `json:"large_image"`
		}
	}
}

type discord struct {
	conn    net.Conn
	replies chan reply
	seq     int
}

func (d *discord) listen() {
	defer close(d.replies)
	defer d.conn.Close()
	for {
		op, b, err := readFrame(d.conn)
		if err != nil {
			return
		}
		switch op {
		case 1:
			var r reply
			if json.Unmarshal(b, &r) != nil {
				return
			}
			if r.Evt == "READY" || r.Evt == "ERROR" || r.Cmd == "SET_ACTIVITY" {
				select {
				case d.replies <- r:
				default:
					return
				}
			}
		case 2:
			return
		case 3:
			if send(d.conn, 4, b) != nil {
				return
			}
		}
	}
}

func (d *discord) request(op uint32, body any, nonce string) (reply, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return reply{}, err
	}
	d.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	err = send(d.conn, op, b)
	d.conn.SetWriteDeadline(time.Time{})
	if err != nil {
		return reply{}, err
	}
	timer := time.NewTimer(6 * time.Second)
	defer timer.Stop()
	for {
		select {
		case r, ok := <-d.replies:
			if !ok {
				return reply{}, io.EOF
			}
			if r.Evt == "ERROR" {
				return reply{}, fmt.Errorf("Discord RPC error %d", r.Data.Code)
			}
			if (op == 0 && r.Evt == "READY") || (op == 1 && r.Cmd == "SET_ACTIVITY" && r.Nonce == nonce) {
				return r, nil
			}
		case <-timer.C:
			return reply{}, errors.New("no Discord acknowledgement")
		}
	}
}

func handshake(c net.Conn) (*discord, error) {
	d := &discord{conn: c, replies: make(chan reply, 4)}
	go d.listen()
	_, err := d.request(0, map[string]any{"v": 1, "client_id": applicationID}, "")
	if err != nil {
		c.Close()
		return nil, err
	}
	return d, nil
}
func connect() (*discord, error) {
	for i := 0; i < 10; i++ {
		path := filepath.Join(runtimeDir, fmt.Sprintf("discord-ipc-%d", i))
		c, err := net.DialTimeout("unix", path, time.Second)
		if err == nil {
			return handshake(c)
		}
	}
	return nil, nil
}
func (d *discord) set(c *card) error {
	d.seq++
	nonce := strconv.Itoa(d.seq)
	r, err := d.request(1, map[string]any{"cmd": "SET_ACTIVITY", "nonce": nonce,
		"args": map[string]any{"pid": os.Getpid(), "activity": c}}, nonce)
	if err != nil {
		return err
	}
	if c != nil && (r.Data.Name != c.Name || r.Data.Assets.Image == "") {
		return errors.New("Discord did not confirm the app name and logo")
	}
	return nil
}
func (d *discord) clear() {
	if d != nil {
		d.set(nil)
		d.conn.Close()
	}
}
