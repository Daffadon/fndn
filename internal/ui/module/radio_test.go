package module

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestRadioArrowUpdatesValue(t *testing.T) {
	r := NewRadioButton([]string{"Gin", "Chi"}, 0)
	r.Focus()
	if _, _ = r.Update(tea.KeyMsg{Type: tea.KeyDown}); r.Value() != "Chi" {
		t.Fatalf("Value() = %v, want Chi", r.Value())
	}
	if _, _ = r.Update(tea.KeyMsg{Type: tea.KeyUp}); r.Value() != "Gin" {
		t.Fatalf("Value() = %v, want Gin", r.Value())
	}
}
