package main_init

import (
	"context"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/daffadon/fndn/internal/app"
	"github.com/daffadon/fndn/internal/ui/dto"
)

type initFinishedMsg struct {
	err error
}
type model struct {
	steps      []dto.Step
	spinner    spinner.Model
	stopwatch  *dto.StopwatchModel
	useCase    *app.InitProjectUseCase
	width      int
	current    int
	progressCh chan string
	errCh      chan error
	logs       string
	err        error
	targetDir  string
	force      bool
	cancel     context.CancelFunc

	loading bool
	done    bool
}

type progressMsg string
