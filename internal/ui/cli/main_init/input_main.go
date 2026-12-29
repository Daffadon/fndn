package main_init

import (
	"context"
	"fmt"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/daffadon/fndn/assets"
	"github.com/daffadon/fndn/internal/app"
	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/infra"
	"github.com/daffadon/fndn/internal/pkg"
	"github.com/daffadon/fndn/internal/ui/dto"
	"github.com/daffadon/fndn/internal/ui/module"
	"github.com/daffadon/fndn/internal/ui/style"
)

const summaryStep = 9

func newModel(uc *app.InitProjectUseCase, targetDir string, force bool) model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))

	steps := []dto.Step{
		{
			Label: "Go module name",
			Input: module.NewTextInput("github.com/your-name/project", ""),
			Validate: func(v any) error {
				s, ok := v.(string)
				if !ok {
					return fmt.Errorf("module name must be a string")
				}
				return pkg.ValidateModuleName(s)
			},
		},
		{
			Label:    "Initialize Git repo",
			Input:    module.NewCheckbox("Init git?", true),
			Validate: nil,
		},
		{
			Label:    "Initialize hot reload with air",
			Input:    module.NewCheckbox("Init air?", true),
			Validate: nil,
		},
		{
			Label:    "Generated set of module",
			Input:    module.NewRadioButton([]string{"Default", "Custom"}, 0),
			Validate: nil,
		},
		{
			Label:    "Framework",
			Input:    module.NewRadioButton([]string{"Gin", "Chi", "Echo", "Fiber", "Gorilla/mux"}, 0),
			Validate: nil,
		},
		{
			Label:    "Database",
			Input:    module.NewRadioButton([]string{"Postgresql", "MariaDB", "ClickHouse", "MongoDB", "FerretDB", "Neo4j", "None"}, 0),
			Validate: nil,
		},
		{
			Label:    "Message Queue",
			Input:    module.NewRadioButton([]string{"Nats", "RabbitMQ", "Kafka", "Amazon SQS", "None"}, 0),
			Validate: nil,
		},
		{
			Label:    "In-memory Store",
			Input:    module.NewRadioButton([]string{"Redis", "Valkey", "Dragonfly", "Redict", "None"}, 0),
			Validate: nil,
		},
		{
			Label:    "Object Storage",
			Input:    module.NewRadioButton([]string{"RustFS", "SeaweedFS", "MinIO", "None"}, 0),
			Validate: nil,
		},
		{
			Label:    "Review & scaffold",
			Input:    module.NewCheckbox("Overwrite existing files if target directory is not empty", false),
			Validate: nil,
		},
	}

	steps[0].Input.Focus()

	return model{
		steps:      steps,
		current:    0,
		spinner:    sp,
		useCase:    uc,
		targetDir:  targetDir,
		force:      force,
		stopwatch:  &dto.StopwatchModel{},
		progressCh: make(chan string),
		errCh:      make(chan error, 1),
	}
}

func RunModuleInput(targetDir string, force bool) error {
	uc := &app.InitProjectUseCase{Runner: infra.NewCommandRunner()}
	p := tea.NewProgram(newModel(uc, targetDir, force))
	fm, err := p.Run()
	if err != nil {
		return err
	}
	if m, ok := fm.(model); ok {
		return m.err
	}
	return nil
}

func RunHeadless(ctx context.Context, p *domain.Project) error {
	uc := &app.InitProjectUseCase{Runner: infra.NewCommandRunner()}
	progress := make(chan string)
	errCh := make(chan error, 1)
	go func() {
		err := uc.Run(ctx, p, progress)
		close(progress)
		errCh <- err
	}()
	for msg := range progress {
		fmt.Println(msg)
	}
	return <-errCh
}

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, m.spinner.Tick)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil
	case tea.KeyMsg:
		if m.loading {
			if msg.String() == "ctrl+c" || msg.String() == "esc" {
				if m.cancel != nil {
					m.cancel()
					m.logs = "Cancelling..."
				}
			}
			return m, nil
		}
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "shift+tab":
			m.prevStep()
		case "enter":
			step := m.steps[m.current]
			m.err = nil
			if m.current == summaryStep {
				if step := m.steps[0]; step.Validate != nil {
					if err := step.Validate(step.Input.Value()); err != nil {
						m.err = err
						return m, nil
					}
				}
				if err := m.validateTarget(); err != nil {
					m.err = err
					return m, nil
				}
				cmd := m.submit()
				return m, cmd
			}
			if step.Validate != nil {
				if err := step.Validate(step.Input.Value()); err != nil {
					m.err = err
					return m, nil
				}
			}
			if m.current == 3 && m.isDefault() {
				m.goTo(summaryStep)
				return m, nil
			}
			if m.current < len(m.steps)-1 {
				m.nextStep()
			} else {
				cmd := m.submit()
				return m, cmd
			}
		}

	case initFinishedMsg:
		m.loading = false
		m.done = true
		m.stopwatch.Stop()
		m.err = msg.err
		return m, tea.Quit

	case progressMsg:
		m.logs = string(msg)
		return m, m.waitForProgress()
	}

	if m.loading {
		var spCmd tea.Cmd
		m.spinner, spCmd = m.spinner.Update(msg)
		return m, spCmd
	}

	in, cmd := m.steps[m.current].Input.Update(msg)
	m.steps[m.current].Input = in
	return m, cmd
}

func (m model) View() string {
	logo := style.BlueStyle.Render(assets.Logo)
	switch {
	case m.loading:
		return logo + "\n" + m.viewLoading()
	case m.done:
		return logo + "\n" + m.viewDone()
	default:
		return logo + "\n" + m.viewStep()
	}
}
