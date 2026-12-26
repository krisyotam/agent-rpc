package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if runtimeDir == "" {
		runtimeDir = fmt.Sprintf("/run/user/%d", os.Getuid())
	}
	screen, err := openScreen()
	if err != nil {
		log.Fatal(err)
	}
	defer screen.c.Close()
	defer screen.terminal.close()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	tick := time.NewTicker(1500 * time.Millisecond)
	defer tick.Stop()
	var sessions sessions
	var rpc *discord
	defer func() { rpc.clear() }()
	var current agent
	var start int64
	var next time.Time
	for {
		now := time.Now()
		a, since := sessions.choose(screen.scan(), now)
		switch {
		case a == "":
			rpc.clear()
			rpc = nil
			current = ""
		case !now.Before(next) && (rpc == nil || current != a || start != since):
			next = now.Add(5 * time.Second)
			if rpc == nil {
				rpc, err = connect()
			}
			if err == nil && rpc != nil {
				err = rpc.set(activity(a, since))
				if err == nil {
					current, start = a, since
					log.Printf("Discord confirmed %s", a)
				}
			}
			if err != nil {
				log.Printf("Retrying Discord connection (%v)", err)
				if rpc != nil {
					rpc.conn.Close()
					rpc = nil
				}
				next = now.Add(12 * time.Second)
			}
		}
		var disconnected <-chan reply
		if rpc != nil {
			disconnected = rpc.replies
		}
		select {
		case <-stop:
			return
		case <-tick.C:
		case <-disconnected:
			rpc.conn.Close()
			rpc = nil
		}
	}
}
