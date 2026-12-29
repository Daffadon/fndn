package main_init

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/pkg"
	"github.com/daffadon/fndn/internal/ui/helper"
	"github.com/daffadon/fndn/internal/ui/style"
)

func (m *model) goTo(index int) {
	m.steps[m.current].Input.Blur()
	m.current = index
	m.steps[index].Input.Focus()
}

func (m *model) nextStep() {
	if m.current < len(m.steps)-1 {
		m.goTo(m.current + 1)
	}
}

func (m *model) prevStep() {
	if m.loading || m.current == 0 {
		return
	}
	if m.current == summaryStep && m.isDefault() {
		m.goTo(3)
		return
	}
	m.goTo(m.current - 1)
}

func (m *model) isDefault() bool {
	v, ok := m.steps[3].Input.Value().(string)
	return ok && strings.EqualFold(v, "default")
}

func (m *model) overwriteChecked() bool {
	v, ok := m.steps[summaryStep].Input.Value().(bool)
	return ok && v
}

func (m *model) buildProject(force bool) domain.Project {
	p := domain.Project{
		Git:           false,
		Air:           false,
		Framework:     "gin",
		Database:      "postgresql",
		MQ:            "nats",
		InMemory:      "redis",
		ObjectStorage: "rustfs",
		Force:         force || m.force,
	}
	p.Path = &m.targetDir

	moduleName := strings.TrimSpace(m.steps[0].Input.Value().(string))
	p.ModuleName = moduleName
	p.Name = pkg.ProjectName(moduleName)

	if v, ok := m.steps[1].Input.Value().(bool); ok {
		p.Git = v
	}
	if v, ok := m.steps[2].Input.Value().(bool); ok {
		p.Air = v
	}
	if !m.isDefault() {
		if v, ok := m.steps[4].Input.Value().(string); ok {
			p.Framework = strings.ToLower(v)
		}
		if v, ok := m.steps[5].Input.Value().(string); ok {
			p.Database = strings.ToLower(v)
		}
		if v, ok := m.steps[6].Input.Value().(string); ok {
			p.MQ = strings.ToLower(v)
		}
		if v, ok := m.steps[7].Input.Value().(string); ok {
			p.InMemory = strings.ToLower(v)
		}
		if v, ok := m.steps[8].Input.Value().(string); ok {
			p.ObjectStorage = strings.ToLower(v)
		}
	}
	return p
}

func targetPath(p *domain.Project) string {
	if p.Path != nil && *p.Path != "" {
		return *p.Path
	}
	return p.Name
}

func (m *model) validateTarget() error {
	p := m.buildProject(m.overwriteChecked())
	dir := targetPath(&p)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(entries) == 0 || m.force || m.overwriteChecked() {
		return nil
	}
	return fmt.Errorf("target directory %q contains %d existing item(s); enable overwrite or rerun with --force", dir, len(entries))
}

func (m *model) viewLoading() string {
	width := m.width
	if width <= 0 {
		width = 80 // fallback until WindowSizeMsg arrives
	}
	line := fmt.Sprintf(
		"%s %s | elapsed: %.1fs | Esc to cancel",
		m.spinner.View(),
		m.logs,
		m.stopwatch.Elapsed().Seconds(),
	)
	return helper.PadOrTruncate(line, width)
}

func (m *model) viewDone() string {
	if m.err != nil {
		if errors.Is(m.err, context.Canceled) {
			return "Cancelled.\n"
		}
		return fmt.Sprintf("❌ Failed: %v\n\nTip: partial scaffold may exist; rerun with --force to resume.\n", m.err)
	}
	p := m.buildProject(false)
	pn := style.BlueStyle.Render(p.Name)
	s := fmt.Sprintf(
		"project %s has been generated!\nelapsed time: %.1fs\n",
		pn,
		m.stopwatch.Elapsed().Seconds(),
	)
	if m.logs != "" {
		s += m.logs + "\n"
	}
	s += fmt.Sprintf("\nNext steps:\n  cd %s\n  make dev-start\n  make run\n", targetPath(&p))
	return s
}

func (m *model) viewStep() string {
	var s string
	s += "\nThis will create a new Go module and scaffold a basic clean-code architecture\n"

	switch m.current {
	case 0:
		s += style.BlueStyle.Render("enter your module name\n")
	case 1:
		s += style.BlueStyle.Render("would you init git also?\n")
	case 2:
		s += style.BlueStyle.Render("would you use air for hot reload?\n")
	case 3:
		s += style.BlueStyle.Render("which set would you generate?\n")
	case 4:
		s += style.BlueStyle.Render("which framework would you use?\n")
	case 5:
		s += style.BlueStyle.Render("which database would you use?\n")
	case 6:
		s += style.BlueStyle.Render("which message queue would you connect?\n")
	case 7:
		s += style.BlueStyle.Render("which in-memory store would you use?\n")
	case 8:
		s += style.BlueStyle.Render("which object storage would you choose?\n")
	case summaryStep:
		s += style.BlueStyle.Render("review and confirm\n")
		s += m.summaryText()
	}

	s += "\n"
	content := m.steps[m.current].Input.View()
	s += fmt.Sprintf("%s\n\n", content)

	if m.err != nil {
		s += style.ErrorStyle.Render(fmt.Sprintf("\n⚠️  %v\n", m.err))
	}

	if m.current == summaryStep {
		s += "(Enter to scaffold; Shift+Tab to go back; Esc to cancel)\n"
	} else if m.current == 3 && m.isDefault() {
		s += "(Enter to review; Shift+Tab to go back; Esc to cancel)\n"
	} else if m.current < len(m.steps)-1 {
		s += "(Enter to continue; Shift+Tab to go back; Esc to cancel)\n"
	}
	return s
}

func (m *model) summaryText() string {
	p := m.buildProject(m.overwriteChecked())
	setLabel := "Custom"
	if m.isDefault() {
		setLabel = "Default"
	}
	yesNo := func(b bool) string {
		if b {
			return "yes"
		}
		return "no"
	}
	s := fmt.Sprintf("  module: %s\n", p.ModuleName)
	s += fmt.Sprintf("  target: %s\n", targetPath(&p))
	s += fmt.Sprintf("  git: %s | air: %s | set: %s\n", yesNo(p.Git), yesNo(p.Air), setLabel)
	s += fmt.Sprintf("  framework: %s\n", p.Framework)
	s += fmt.Sprintf("  database: %s\n", p.Database)
	s += fmt.Sprintf("  mq: %s\n", p.MQ)
	s += fmt.Sprintf("  cache: %s\n", p.InMemory)
	s += fmt.Sprintf("  storage: %s\n", p.ObjectStorage)
	if entries, err := os.ReadDir(targetPath(&p)); err == nil && len(entries) > 0 {
		s += style.ErrorStyle.Render(fmt.Sprintf("  warning: target contains %d existing item(s): ", len(entries)))
		names := make([]string, 0, 5)
		for i, e := range entries {
			if i >= 5 {
				names = append(names, "...")
				break
			}
			names = append(names, e.Name())
		}
		s += strings.Join(names, ", ") + "\n"
	}
	return s
}

func (m *model) submit() tea.Cmd {
	m.stopwatch.Start()
	project := m.buildProject(m.overwriteChecked())
	m.loading = true
	m.err = nil
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	return tea.Batch(m.waitForProgress(), m.runInitProject(ctx, cancel, project), m.spinner.Tick)
}

func (m *model) runInitProject(ctx context.Context, cancel context.CancelFunc, p domain.Project) tea.Cmd {
	return func() tea.Msg {
		go func() {
			defer cancel()
			err := m.useCase.Run(ctx, &p, m.progressCh)
			close(m.progressCh)
			m.errCh <- err
			close(m.errCh)
		}()
		return m.waitForProgress()
	}
}

func (m *model) waitForProgress() tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-m.progressCh
		if !ok {
			err := <-m.errCh
			return initFinishedMsg{err: err}
		}
		return progressMsg(msg)
	}
}
