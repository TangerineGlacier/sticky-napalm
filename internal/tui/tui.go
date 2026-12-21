// Package tui is the Picker: list, Switch, add, edit and delete Profiles.
package tui

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/TangerineGlacier/sticky-napalm/internal/gitident"
	"github.com/TangerineGlacier/sticky-napalm/internal/store"
	"github.com/TangerineGlacier/sticky-napalm/internal/verify"
)

var (
	purple  = lipgloss.Color("135")
	title   = lipgloss.NewStyle().Bold(true).Foreground(purple)
	accent  = lipgloss.NewStyle().Foreground(purple)
	sel     = lipgloss.NewStyle().Bold(true).Foreground(purple)
	dim     = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	errSty  = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	okSty   = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	boxSty  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(purple).Padding(0, 1)
	labelSt = lipgloss.NewStyle().Width(14)
)

type mode int

const (
	listMode mode = iota
	formMode
	confirmMode
	busyMode
)

// form field indexes; fProvider is a toggle, not a text input.
const (
	fName = iota
	fProvider
	fHost
	fUser
	fCommitName
	fEmail
	fToken
	nFields
)

var labels = [nFields]string{"Name", "Provider", "Host", "Username", "Commit name", "Commit email", "Token"}

type Model struct {
	mode     mode
	profiles []store.Profile
	active   string
	cursor   int
	status   string
	err      string

	inputs   [nFields]textinput.Model
	provider store.Provider
	focus    int
	editing  *store.Profile // the Profile being edited; nil when adding

	busyText string
	Switched bool // a Switch happened before quitting
}

type savedMsg struct {
	name      string
	activated bool
	edited    bool
	err       error
}
type prefillMsg struct{ login, token string }

func New() (*Model, error) {
	m := &Model{}
	if err := m.reload(); err != nil {
		return nil, err
	}
	if len(m.profiles) == 0 {
		m.status = "No profiles yet — press a to add one."
	} else if m.active == "" {
		m.status = "No active profile — pick one with enter."
	}
	return m, nil
}

func (m *Model) reload() error {
	ps, err := store.Load()
	if err != nil {
		return err
	}
	a, err := store.ActiveName()
	if err != nil {
		return err
	}
	m.profiles, m.active = ps, a
	if m.cursor >= len(ps) {
		m.cursor = max(0, len(ps)-1)
	}
	for i, p := range ps {
		if strings.EqualFold(p.Name, a) && m.cursor == 0 {
			m.cursor = i
		}
	}
	return nil
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.mode {
		case listMode:
			return m.updateList(msg)
		case formMode:
			return m.updateForm(msg)
		case confirmMode:
			return m.updateConfirm(msg)
		}
	case prefillMsg:
		if m.mode == formMode {
			if msg.login != "" && m.inputs[fUser].Value() == "" {
				m.inputs[fUser].SetValue(msg.login)
				m.inputs[fName].SetValue(msg.login)
			}
			if msg.token != "" && m.inputs[fToken].Value() == "" {
				m.inputs[fToken].SetValue(msg.token)
				m.status = "Prefilled from your current gh login — check and press enter on Token to save."
			}
		}
	case savedMsg:
		if msg.err != nil {
			m.mode, m.err = formMode, msg.err.Error()
			return m, nil
		}
		_ = m.reload()
		for i, p := range m.profiles {
			if p.Name == msg.name {
				m.cursor = i
			}
		}
		m.mode, m.err = listMode, ""
		m.status = "Added " + msg.name + "."
		if msg.edited {
			m.status = "Updated " + msg.name + "."
		}
		if msg.activated {
			m.status += " It is now the active profile."
			m.Switched = true
		}
	}
	if m.mode == formMode {
		var cmd tea.Cmd
		m.inputs[m.focus], cmd = m.inputs[m.focus].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) updateList(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.err = ""
	switch k.String() {
	case "q", "esc":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.profiles)-1 {
			m.cursor++
		}
	case "enter":
		if len(m.profiles) == 0 {
			return m, nil
		}
		p := m.profiles[m.cursor]
		if err := gitident.Switch(p); err != nil {
			m.err = err.Error()
			return m, nil
		}
		m.Switched = true
		m.active = p.Name
		return m, tea.Quit
	case "a":
		return m, m.openForm(nil)
	case "e":
		if len(m.profiles) > 0 {
			p := m.profiles[m.cursor]
			return m, m.openForm(&p)
		}
	case "d":
		if len(m.profiles) > 0 {
			m.mode = confirmMode
		}
	}
	return m, nil
}

func (m *Model) updateConfirm(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "y", "Y":
		name := m.profiles[m.cursor].Name
		wasActive := strings.EqualFold(name, m.active)
		if err := store.Delete(name); err != nil {
			m.err = err.Error()
		} else {
			m.status = "Deleted " + name + " and its Keychain token."
			if wasActive {
				m.status += " No active profile — pick one with enter."
			}
		}
		_ = m.reload()
	default:
		m.status = ""
	}
	m.mode = listMode
	return m, nil
}

// openForm opens the add form, or the edit form pre-filled with *edit.
func (m *Model) openForm(edit *store.Profile) tea.Cmd {
	m.mode, m.err, m.status = formMode, "", ""
	m.editing = edit
	m.provider = store.GitHub
	m.focus = fName
	for i := range m.inputs {
		ti := textinput.New()
		ti.Prompt = ""
		ti.CharLimit = 200
		ti.Cursor.Style = accent
		m.inputs[i] = ti
	}
	m.inputs[fName].Placeholder = "Work"
	m.inputs[fHost].SetValue(m.provider.DefaultHost())
	m.inputs[fToken].EchoMode = textinput.EchoPassword
	m.inputs[fToken].EchoCharacter = '•'
	m.inputs[fToken].Placeholder = "personal access token"
	name, email := gitident.GlobalIdentity()
	m.inputs[fCommitName].SetValue(name)
	if len(m.profiles) == 0 {
		m.inputs[fEmail].SetValue(email)
	}
	if edit != nil {
		m.provider = edit.Provider
		m.inputs[fName].SetValue(edit.Name)
		m.inputs[fHost].SetValue(edit.Host)
		m.inputs[fUser].SetValue(edit.Username)
		m.inputs[fCommitName].SetValue(edit.CommitName)
		m.inputs[fEmail].SetValue(edit.Email)
		m.inputs[fToken].Placeholder = "blank keeps the saved token"
		m.inputs[fName].Focus()
		return textinput.Blink
	}
	m.inputs[fName].Focus()
	if len(m.profiles) == 0 {
		return prefillFromGh
	}
	return textinput.Blink
}

// prefillFromGh offers the current gh login as the first Profile.
func prefillFromGh() tea.Msg {
	login, err := exec.Command("gh", "api", "user", "--jq", ".login").Output()
	if err != nil {
		return prefillMsg{}
	}
	tok, _ := exec.Command("gh", "auth", "token").Output()
	return prefillMsg{login: strings.TrimSpace(string(login)), token: strings.TrimSpace(string(tok))}
}

func (m *Model) setFocus(i int) tea.Cmd {
	m.inputs[m.focus].Blur()
	m.focus = (i + nFields) % nFields
	if m.focus == fProvider {
		return nil
	}
	return m.inputs[m.focus].Focus()
}

func (m *Model) updateForm(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc":
		m.mode, m.err = listMode, ""
		return m, nil
	case "tab", "down":
		return m, m.setFocus(m.focus + 1)
	case "shift+tab", "up":
		return m, m.setFocus(m.focus - 1)
	case "enter":
		if m.focus != fToken {
			return m, m.setFocus(m.focus + 1)
		}
		return m, m.submit()
	}
	if m.focus == fProvider {
		switch k.String() {
		case "left", "right", " ", "h", "l":
			old := m.provider.DefaultHost()
			if m.provider == store.GitHub {
				m.provider = store.GitLab
			} else {
				m.provider = store.GitHub
			}
			if m.inputs[fHost].Value() == old || m.inputs[fHost].Value() == "" {
				m.inputs[fHost].SetValue(m.provider.DefaultHost())
			}
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.inputs[m.focus], cmd = m.inputs[m.focus].Update(k)
	return m, cmd
}

func (m *Model) submit() tea.Cmd {
	v := func(i int) string { return strings.TrimSpace(m.inputs[i].Value()) }
	p := store.Profile{
		Name: v(fName), Provider: m.provider, Host: strings.ToLower(v(fHost)),
		Username: v(fUser), CommitName: v(fCommitName), Email: v(fEmail),
	}
	token := v(fToken)
	if err := p.Validate(); err != nil {
		m.err = err.Error()
		return nil
	}
	if token == "" && m.editing == nil {
		m.err = "token is required"
		return nil
	}
	if q, ok := store.Find(m.profiles, p.Name); ok && (m.editing == nil || !strings.EqualFold(q.Name, m.editing.Name)) {
		m.err = fmt.Sprintf("a profile named %q already exists", p.Name)
		return nil
	}
	if m.editing != nil {
		return m.submitEdit(*m.editing, p, token)
	}
	m.mode, m.err = busyMode, ""
	m.busyText = "Checking token with " + p.Host + "…"
	noActive := m.active == ""
	return func() tea.Msg {
		if err := verify.Token(p, token); err != nil {
			return savedMsg{err: err}
		}
		if err := store.Add(p, token); err != nil {
			return savedMsg{err: err}
		}
		if noActive {
			if err := gitident.Switch(p); err != nil {
				return savedMsg{name: p.Name, err: err}
			}
			return savedMsg{name: p.Name, activated: true}
		}
		return savedMsg{name: p.Name}
	}
}

// submitEdit saves changes to old. The token is checked again when a new one
// is entered or when the account it must belong to changed; if old is the
// Active Profile, git's global identity is updated to match.
func (m *Model) submitEdit(old, p store.Profile, token string) tea.Cmd {
	recheck := token != "" || p.Provider != old.Provider ||
		!strings.EqualFold(p.Host, old.Host) || !strings.EqualFold(p.Username, old.Username)
	wasActive := strings.EqualFold(old.Name, m.active)
	m.mode, m.err = busyMode, ""
	m.busyText = "Saving…"
	if recheck {
		m.busyText = "Checking token with " + p.Host + "…"
	}
	return func() tea.Msg {
		if recheck {
			t := token
			if t == "" {
				saved, err := store.Token(old.Name)
				if err != nil {
					return savedMsg{err: fmt.Errorf("no saved token to check — enter one: %w", err)}
				}
				t = saved
			}
			if err := verify.Token(p, t); err != nil {
				return savedMsg{err: err}
			}
		}
		if err := store.Update(old.Name, p, token); err != nil {
			return savedMsg{err: err}
		}
		if wasActive {
			if err := gitident.Switch(p); err != nil {
				return savedMsg{name: p.Name, edited: true, err: err}
			}
		}
		return savedMsg{name: p.Name, edited: true}
	}
}

func (m *Model) View() string {
	var b strings.Builder
	b.WriteString(title.Render("sticky") + dim.Render(" — choose profile") + "\n\n")
	switch m.mode {
	case listMode, confirmMode:
		if len(m.profiles) == 0 {
			b.WriteString(dim.Render("  (none)") + "\n")
		}
		for i, p := range m.profiles {
			dot, name := "  ", fmt.Sprintf("%-20s", p.Name)
			rest := fmt.Sprintf(" %-7s %s", p.Provider, dim.Render(p.Username+"@"+p.Host))
			if strings.EqualFold(p.Name, m.active) {
				dot = accent.Render("● ")
				rest += accent.Render("  (active)")
			}
			if i == m.cursor {
				b.WriteString(sel.Render("› ") + dot + sel.Render(name) + rest + "\n")
			} else {
				b.WriteString("  " + dot + name + rest + "\n")
			}
		}
		b.WriteString("\n")
		if m.mode == confirmMode {
			b.WriteString(errSty.Render(fmt.Sprintf("Delete %s and its Keychain token? y/N", m.profiles[m.cursor].Name)) + "\n")
		} else {
			b.WriteString(dim.Render("↑/↓ move · enter switch · a add · e edit · d delete · q quit") + "\n")
		}
	case formMode, busyMode:
		if m.editing != nil {
			b.WriteString(dim.Render("Editing "+m.editing.Name) + "\n")
		}
		var f strings.Builder
		for i := 0; i < nFields; i++ {
			lab := labelSt.Render(labels[i])
			if i == m.focus && m.mode == formMode {
				lab = sel.Render(labelSt.Render(labels[i]))
			}
			val := m.inputs[i].View()
			if i == fProvider {
				val = "‹ " + string(m.provider) + " ›"
				if m.focus == fProvider {
					val = sel.Render(val) + dim.Render("  ←/→ to change")
				}
			}
			f.WriteString(lab + val + "\n")
		}
		b.WriteString(boxSty.Render(strings.TrimRight(f.String(), "\n")) + "\n")
		if m.mode == busyMode {
			b.WriteString(accent.Render(m.busyText) + "\n")
		} else {
			b.WriteString(dim.Render("tab/↑/↓ move · enter next (on Token: save) · esc cancel") + "\n")
		}
	}
	if m.err != "" {
		b.WriteString(errSty.Render("✗ "+m.err) + "\n")
	} else if m.status != "" {
		b.WriteString(okSty.Render(m.status) + "\n")
	}
	return b.String()
}

// Run opens the Picker and reports whether a Switch happened.
func Run() (bool, error) { return run("") }

// RunEdit opens the Picker straight on the edit form for the named Profile.
func RunEdit(name string) error {
	_, err := run(name)
	return err
}

func run(edit string) (bool, error) {
	m, err := New()
	if err != nil {
		return false, err
	}
	if edit != "" {
		p, ok := store.Find(m.profiles, edit)
		if !ok {
			return false, fmt.Errorf("no profile named %q", edit)
		}
		m.openForm(&p)
	}
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return false, err
	}
	fm := final.(*Model)
	if fm.Switched && fm.active != "" {
		fmt.Println(accent.Render("sticky: now using " + fm.active))
	}
	return fm.Switched, nil
}
