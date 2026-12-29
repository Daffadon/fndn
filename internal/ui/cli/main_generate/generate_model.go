package main_generate

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/daffadon/fndn/assets"
	"github.com/daffadon/fndn/internal/app"
	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/infra"
	"github.com/daffadon/fndn/internal/ui/dto"
	"github.com/daffadon/fndn/internal/ui/helper"
	"github.com/daffadon/fndn/internal/ui/module"
	"github.com/daffadon/fndn/internal/ui/style"
)

func NewModel(ig *app.InitGenerate, configType domain.GeneratorType, label string, options []string) GenerateModel {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))

	steps := []dto.Step{
		{
			Label: label,
			Input: module.NewRadioButton(options, 0),
		},
	}
	steps[0].Input.Focus()
	return GenerateModel{
		Steps:      steps,
		Spinner:    sp,
		Ig:         ig,
		ConfigType: configType,
		Stopwatch:  &dto.StopwatchModel{},
		ProgressCh: make(chan string),
		ErrCh:      make(chan error, 1),
	}
}

func Run(configType domain.GeneratorType, label string, options []string) error {
	ig := &app.InitGenerate{Runner: infra.NewCommandRunner()}
	p := tea.NewProgram(NewModel(ig, configType, label, options))
	fm, err := p.Run()
	if err != nil {
		return err
	}
	if m, ok := fm.(GenerateModel); ok {
		return m.Err
	}
	return nil
}

func RunHeadless(ctx context.Context, configType domain.GeneratorType, label string, options []string, value string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	v := strings.ToLower(strings.TrimSpace(value))
	valid := false
	for _, o := range options {
		if strings.ToLower(o) == v {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("unknown %s %q; valid values: %s", configType, value, strings.ToLower(strings.Join(options, ", ")))
	}
	ig := &app.InitGenerate{Runner: infra.NewCommandRunner()}
	g := &domain.Generator{Type: configType, Value: v}
	progress := make(chan string)
	errCh := make(chan error, 1)
	go func() {
		err := ig.Run(ctx, g, progress)
		close(progress)
		errCh <- err
	}()
	for msg := range progress {
		fmt.Println(msg)
	}
	return <-errCh
}

type emitFinishedMsg struct {
	err error
}
type progressMsg string
type GenerateModel struct {
	Steps      []dto.Step
	Spinner    spinner.Model
	Stopwatch  *dto.StopwatchModel
	Ig         *app.InitGenerate
	Width      int
	Current    int
	ProgressCh chan string
	ErrCh      chan error
	Logs       string
	ConfigType domain.GeneratorType
	ValueType  string
	Err        error
	Cancel     context.CancelFunc

	Loading bool
	Done    bool
}

func (m GenerateModel) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, m.Spinner.Tick)
}

func (m GenerateModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		return m, nil
	case tea.KeyMsg:
		if m.Loading {
			if msg.String() == "ctrl+c" || msg.String() == "esc" {
				if m.Cancel != nil {
					m.Cancel()
					m.Logs = "Cancelling..."
				}
			}
			return m, nil
		}
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "enter":
			m.Err = nil
			step := m.Steps[m.Current]
			if step.Validate != nil {
				if err := step.Validate(step.Input.Value()); err != nil {
					m.Err = err
					return m, nil
				}
			}
			cmd := m.submit()
			return m, cmd
		}

	case emitFinishedMsg:
		m.Loading = false
		m.Done = true
		m.Stopwatch.Stop()
		m.Err = msg.err
		return m, tea.Quit

	case progressMsg:
		m.Logs = string(msg)
		return m, m.waitForProgress()
	}

	if m.Loading {
		var spCmd tea.Cmd
		m.Spinner, spCmd = m.Spinner.Update(msg)
		return m, spCmd
	}

	in, cmd := m.Steps[m.Current].Input.Update(msg)
	m.Steps[m.Current].Input = in
	return m, cmd
}

func (m GenerateModel) View() string {
	logo := style.BlueStyle.Render(assets.Logo)
	switch {
	case m.Loading:
		return logo + "\n" + m.viewLoading()
	case m.Done:
		return logo + "\n" + m.viewDone()
	default:
		return logo + "\n" + m.viewStep()
	}
}

func (m *GenerateModel) viewLoading() string {
	width := m.Width
	if width <= 0 {
		width = 80 // fallback until WindowSizeMsg arrives
	}
	line := fmt.Sprintf(
		"%s %s | elapsed: %.1fs | Esc to cancel",
		m.Spinner.View(),
		m.Logs,
		m.Stopwatch.Elapsed().Seconds(),
	)
	return helper.PadOrTruncate(line, width)
}

func (m *GenerateModel) viewDone() string {
	if m.Err != nil {
		if errors.Is(m.Err, context.Canceled) {
			return "Cancelled.\n"
		}
		return fmt.Sprintf("❌ Failed: %v\n", m.Err)
	}
	s := fmt.Sprintf(
		"%s - %s has been generated and wired into the project!\nelapsed time: %.1fs\n",
		m.ConfigType,
		m.ValueType,
		m.Stopwatch.Elapsed().Seconds(),
	)
	if m.Logs != "" {
		s += m.Logs + "\n"
	}
	s += "Updated project wiring: container, config, compose, env example, and related infra.\n"
	return s
}

func (m *GenerateModel) viewStep() string {
	var s string
	switch m.ConfigType {
	case "framework":
		s += "This will switch the project to the chosen http framework and update handlers and wiring\n"
	case "database":
		s += "This will generate the chosen database config and update querier and wiring\n"
	case "mq":
		s += "This will generate the chosen message queue config and update infra and wiring\n"
	case "cache":
		s += "This will generate the chosen cache config and update infra and wiring\n"
	case "storage":
		s += "This will generate the chosen object storage config and update infra and wiring\n"
	}

	s += "\n"
	content := m.Steps[m.Current].Input.View()

	s += fmt.Sprintf("%s\n\n", content)

	if m.Err != nil {
		s += style.ErrorStyle.Render(fmt.Sprintf("\n⚠️  %v\n", m.Err))
	}
	return s
}

func (m *GenerateModel) submit() tea.Cmd {
	m.Stopwatch.Start()
	g := &domain.Generator{
		Type: m.ConfigType,
	}
	if v, ok := m.Steps[0].Input.Value().(string); ok {
		m.ValueType = strings.ToLower(v)
		g.Value = strings.ToLower(v)
	}

	m.Loading = true
	m.Err = nil
	ctx, cancel := context.WithCancel(context.Background())
	m.Cancel = cancel
	return tea.Batch(m.waitForProgress(), m.runInitProject(ctx, cancel, g), m.Spinner.Tick)
}

func (m *GenerateModel) runInitProject(ctx context.Context, cancel context.CancelFunc, g *domain.Generator) tea.Cmd {
	return func() tea.Msg {
		go func() {
			defer cancel()
			err := m.Ig.Run(ctx, g, m.ProgressCh)
			close(m.ProgressCh)
			m.ErrCh <- err
			close(m.ErrCh)
		}()
		return m.waitForProgress()
	}
}

func (m *GenerateModel) waitForProgress() tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-m.ProgressCh
		if !ok {
			err := <-m.ErrCh
			return emitFinishedMsg{err: err}
		}
		return progressMsg(msg)
	}
}
