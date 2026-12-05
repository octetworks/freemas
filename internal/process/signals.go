package process

import (
	"context"
	"os"
	"os/signal"
)

type Signals struct {
	ctx      context.Context
	ch       chan os.Signal
	handlers map[os.Signal]func()
	done     chan struct{}
}

func (s *Signals) watch() {
	defer close(s.done)

	for {
		select {
		case <-s.ctx.Done():
			signal.Stop(s.ch)
			return
		case sig := <-s.ch:
			if handler, ok := s.handlers[sig]; ok {
				handler()
			}
		}
	}
}

func (s *Signals) OnSignal(sig os.Signal, handler func()) {
	s.handlers[sig] = handler
	signal.Notify(s.ch, sig)
}
