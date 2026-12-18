package tui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zalando/go-keyring"

	"github.com/TangerineGlacier/sticky-napalm/internal/gitident"
	"github.com/TangerineGlacier/sticky-napalm/internal/store"
)

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func env(t *testing.T) {
	keyring.MockInit()
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(d, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("PATH", "/usr/bin:/bin:/opt/homebrew/bin") // no gh prefill noise is fine either way
}

func TestPickerSwitchAddDelete(t *testing.T) {
	env(t)
	m, _ := New()
	if !strings.Contains(m.View(), "No profiles yet") {
		t.Fatal(m.View())
	}
	m.Update(key("a"))
	m.Update(key("tab")) // → Provider
	m.Update(key("right"))
	if m.provider != store.GitLab || m.inputs[fHost].Value() != "gitlab.com" {
		t.Fatalf("toggle: %v %q", m.provider, m.inputs[fHost].Value())
	}
	m.Update(key("esc"))

	for _, p := range []store.Profile{
		{Name: "Personal", Provider: store.GitHub, Host: "github.com", Username: "me", CommitName: "Me", Email: "me@x.io"},
		{Name: "Work", Provider: store.GitLab, Host: "gitlab.com", Username: "mew", CommitName: "Me W", Email: "w@corp.io"},
	} {
		if err := store.Add(p, "tok"); err != nil {
			t.Fatal(err)
		}
	}
	m, _ = New()
	m.Update(key("down"))
	_, cmd := m.Update(key("enter"))
	if !m.Switched || m.active != "Work" || cmd == nil {
		t.Fatalf("switch failed: %+v", m.active)
	}
	if n, e := gitident.GlobalIdentity(); n != "Me W" || e != "w@corp.io" {
		t.Fatalf("identity %q %q", n, e)
	}
	m, _ = New()
	if !strings.Contains(m.View(), "(active)") {
		t.Fatal(m.View())
	}
	m.Update(key("d"))
	if !strings.Contains(m.View(), "Delete Work") {
		t.Fatalf("cursor should start on active profile:\n%s", m.View())
	}
	m.Update(key("y"))
	if a, _ := store.ActiveName(); a != "" || !strings.Contains(m.View(), "No active profile") {
		t.Fatal(m.View())
	}
}
