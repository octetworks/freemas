package process

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/rs/zerolog/log"
)

type Runner func(ctx context.Context, signals *Signals) ExitCode

type Proc struct {
	ctx     context.Context
	cancel  context.CancelFunc
	signals *Signals
	code    ExitCode
}

func New() *Proc {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	return &Proc{
		ctx:    ctx,
		cancel: cancel,
		signals: &Signals{
			ctx:      ctx,
			ch:       make(chan os.Signal, 1),
			handlers: make(map[os.Signal]func()),
			done:     make(chan struct{}),
		},
	}
}

func (p *Proc) recoverPanic() {
	recovered := recover()
	if recovered == nil {
		return
	}

	log.Error().
		Str("panic", fmt.Sprint(recovered)).
		Bytes("stack", debug.Stack()).
		Msg("process panic")

	p.code = ExitSoftware
}

func (p *Proc) stop() {
	p.cancel()
	<-p.signals.done
}

func (p *Proc) run(runner Runner) {
	defer p.recoverPanic()
	defer p.stop()

	go p.signals.handle()

	p.code = runner(p.ctx, p.signals)
}

func (p *Proc) Run(runner Runner) {
	p.run(runner)
	log.Info().Msgf("process exit with code %s", p.code.String())
	os.Exit(p.code.Code())
}
