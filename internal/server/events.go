package server

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type listeners struct {
	mu   sync.Mutex
	all  map[chan string]bool
	stop chan struct{}
}

// sessionsChanged is announced in place of a repository ID.
const sessionsChanged = "sessions"

func (s *Server) announce(what string) {
	s.pages.mu.Lock()
	defer s.pages.mu.Unlock()
	for c := range s.pages.all {
		select {
		case c <- what:
		default: // a page that does not read reloads when it gets the focus
		}
	}
}

// Stop ends the event streams, which would otherwise hold up a shutdown.
func (s *Server) Stop() {
	s.pages.mu.Lock()
	defer s.pages.mu.Unlock()
	if s.pages.stop != nil {
		close(s.pages.stop)
		s.pages.stop = nil
	}
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	c := make(chan string, 16)
	s.pages.mu.Lock()
	if s.pages.all == nil {
		s.pages.all = map[chan string]bool{}
		s.pages.stop = make(chan struct{})
	}
	stop := s.pages.stop
	s.pages.all[c] = true
	s.pages.mu.Unlock()
	defer func() {
		s.pages.mu.Lock()
		delete(s.pages.all, c)
		s.pages.mu.Unlock()
	}()

	w.Header().Set("Content-Type", "text/event-stream")
	out := http.NewResponseController(w)
	fmt.Fprint(w, ": ready\n\n")
	out.Flush()
	beat := time.NewTicker(30 * time.Second) // notices pages that are gone
	defer beat.Stop()
	for {
		msg := ": still here\n\n"
		select {
		case <-r.Context().Done():
			return
		case <-stop:
			return
		case what := <-c:
			msg = "data: " + what + "\n\n"
		case <-beat.C:
		}
		if _, err := fmt.Fprint(w, msg); err != nil || out.Flush() != nil {
			return
		}
	}
}
