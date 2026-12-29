package main_init

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/daffadon/fndn/internal/app"
	"github.com/daffadon/fndn/internal/ui/dto"
	uijob "github.com/daffadon/fndn/internal/ui/job"
)

type initFinishedMsg struct {
	err error
}
type model struct {
	steps     []dto.Step
	spinner   spinner.Model
	stopwatch *dto.StopwatchModel
	useCase   *app.InitProjectUseCase
	width     int
	current   int
	job       *uijob.Job
	logs      string
	err       error
	targetDir string
	force     bool

	loading bool
	done    bool
}

type progressMsg string
