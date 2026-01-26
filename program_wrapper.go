package main

import "bili_danmaku/internal/runner"

// Program is the Wails-bound wrapper around the internal runner.
type Program struct {
	inner *runner.Program
}

func NewProgram() *Program {
	return &Program{inner: runner.NewProgram()}
}

func (p *Program) Start() bool {
	return p.inner.Start()
}

func (p *Program) Stop() bool {
	return p.inner.Stop()
}

func (p *Program) Restart() bool {
	return p.inner.Restart()
}

func (p *Program) Monitor() bool {
	return p.inner.Monitor()
}
