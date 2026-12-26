package main

import "time"

type sessions struct {
	started map[agent]int64
	jobs    map[agent]proc
	recent  []agent
}

// Keep separate timers across focus changes. Never select an unseen
// background CLI just because its process exists.
func (s *sessions) choose(o observation, now time.Time) (agent, int64) {
	if s.started == nil {
		s.started = map[agent]int64{}
		s.jobs = map[agent]proc{}
	}
	for a, p := range s.jobs {
		if live := process(p.pid); live.start == p.start && live.active() {
			o.open[a] = true
		} else {
			delete(s.jobs, a)
		}
	}
	if o.job.pid != 0 {
		s.jobs[o.focus] = o.job
		o.open[o.focus] = true
	}
	keep := s.recent[:0]
	for _, a := range s.recent {
		if !o.open[a] {
			delete(s.started, a)
		} else if a != o.focus {
			keep = append(keep, a)
		}
	}
	s.recent = keep
	if o.focus != "" {
		s.recent = append(s.recent, o.focus)
	}
	if len(s.recent) == 0 {
		// Prefer the original desktop apps when starting with another window focused.
		for _, a := range []agent{"T3 Code", "Codex", "Grok Bot", "Grok Build", "Claude Code", "Claude", "Cursor", "OpenCode", "Antigravity", "ZCode"} {
			if o.open[a] {
				s.recent = append(s.recent, a)
				break
			}
		}
	}
	if len(s.recent) == 0 {
		return "", 0
	}
	a := s.recent[len(s.recent)-1]
	if _, ok := s.started[a]; !ok {
		s.started[a] = now.Unix()
	}
	return a, s.started[a]
}
