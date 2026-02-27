package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"sshelf/config"
)

type mode int

const (
	modeList mode = iota
	modeSearch
	modeForm
	modeDeleteConfirm
)

const formFieldCount = 8

// Column widths for list view (must match viewList fmt.Sprintf)
const (
	colName = 16
	colHost = 16
	colUser = 9
	colPort = 5
	colShortcut = 9
	colDesc  = 24
)

var formLabels = [formFieldCount]string{
	"Name", "Host", "User", "Port", "Identity file", "Password", "Shortcut", "Description",
}

type model struct {
	cfg          *config.Config
	connections  []config.Connection
	filtered     []config.Connection
	selected     int
	mode         mode
	width        int
	height       int
	err          error

	searchInput textinput.Model
	filter      string

	formInput   textinput.Model
	formValues  [formFieldCount]string
	formFocus   int
	formEditID  string

	pendingConnect *config.Connection
}

var (
	headerStyle   = lipgloss.NewStyle().Bold(true)
	selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("62"))
	normalStyle   = lipgloss.NewStyle()
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

func NewModel(cfg *config.Config) model {
	conns := cfg.Connections
	if conns == nil {
		conns = []config.Connection{}
	}
	search := textinput.New()
	search.Placeholder = "filter..."
	search.Width = 40
	form := textinput.New()
	form.Width = 50
	return model{
		cfg:         cfg,
		connections: conns,
		filtered:    conns,
		selected:    0,
		mode:        modeList,
		searchInput: search,
		formInput:   form,
	}
}

type errMsg struct{ err error }

func (m model) Init() tea.Cmd {
	return nil
}

// PendingConnection returns a connection to connect to after quitting the TUI, or nil.
func (m model) PendingConnection() *config.Connection {
	return m.pendingConnect
}

func (m model) filteredList() []config.Connection {
	if m.filter == "" {
		return m.connections
	}
	q := strings.ToLower(m.filter)
	var out []config.Connection
	for _, c := range m.connections {
		if strings.Contains(strings.ToLower(c.Name), q) ||
			strings.Contains(strings.ToLower(c.Host), q) ||
			strings.Contains(strings.ToLower(c.User), q) ||
			strings.Contains(strings.ToLower(c.Shortcut), q) ||
			strings.Contains(strings.ToLower(c.Description), q) {
			out = append(out, c)
		}
	}
	return out
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case errMsg:
		m.err = msg.err
		return m, nil
	}

	switch m.mode {
	case modeSearch:
		if key, ok := msg.(tea.KeyMsg); ok {
			switch key.String() {
			case "esc":
				m.filter = ""
				m.searchInput.SetValue("")
				m.mode = modeList
				m.filtered = m.connections
				if m.selected >= len(m.filtered) && len(m.filtered) > 0 {
					m.selected = len(m.filtered) - 1
				}
				return m, nil
			case "enter":
				if len(m.filtered) > 0 {
					m.pendingConnect = &m.filtered[m.selected]
					return m, tea.Quit
				}
				return m, nil
			case "up", "k":
				if m.selected > 0 {
					m.selected--
				}
				return m, nil
			case "down", "j":
				if m.selected < len(m.filtered)-1 {
					m.selected++
				}
				return m, nil
			}
		}
		m.searchInput, cmd = m.searchInput.Update(msg)
		oldID := ""
		if len(m.filtered) > 0 && m.selected < len(m.filtered) {
			oldID = m.filtered[m.selected].ID
		}
		m.filter = m.searchInput.Value()
		m.filtered = m.filteredList()
		m.selected = 0
		for i, c := range m.filtered {
			if c.ID == oldID {
				m.selected = i
				break
			}
		}
		if m.selected >= len(m.filtered) && len(m.filtered) > 0 {
			m.selected = len(m.filtered) - 1
		}
		return m, cmd

	case modeForm:
		if key, ok := msg.(tea.KeyMsg); ok {
			switch key.String() {
			case "esc":
				m.mode = modeList
				m.formInput.Blur()
				return m, nil
			case "tab":
				m.formValues[m.formFocus] = m.formInput.Value()
				m.formFocus++
				if m.formFocus >= formFieldCount {
					m.submitForm()
					m.mode = modeList
					m.formInput.Blur()
					return m, nil
				}
				m.formInput.SetValue(m.formValues[m.formFocus])
				m.formInput.CursorEnd()
				return m, nil
			case "shift+tab":
				m.formValues[m.formFocus] = m.formInput.Value()
				if m.formFocus > 0 {
					m.formFocus--
					m.formInput.SetValue(m.formValues[m.formFocus])
					m.formInput.CursorEnd()
				}
				return m, nil
			case "enter":
				m.formValues[m.formFocus] = m.formInput.Value()
				m.formFocus++
				if m.formFocus >= formFieldCount {
					m.submitForm()
					m.mode = modeList
					m.formInput.Blur()
					return m, nil
				}
				m.formInput.SetValue(m.formValues[m.formFocus])
				m.formInput.CursorEnd()
				return m, nil
			}
		}
		m.formInput, cmd = m.formInput.Update(msg)
		return m, cmd

	case modeDeleteConfirm:
		if key, ok := msg.(tea.KeyMsg); ok {
			switch key.String() {
			case "y", "Y":
				m.deleteSelected()
				m.mode = modeList
				return m, nil
			case "n", "N", "esc":
				m.mode = modeList
				return m, nil
			}
		}
		return m, nil
	}

	// modeList
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}
			return m, nil
		case "down", "j":
			if m.selected < len(m.filtered)-1 {
				m.selected++
			}
			return m, nil
		case "enter":
			if len(m.filtered) == 0 {
				return m, nil
			}
			m.pendingConnect = &m.filtered[m.selected]
			return m, tea.Quit
		case "n":
			m.startForm("")
			return m, m.formInput.Focus()
		case "e":
			if len(m.filtered) == 0 {
				return m, nil
			}
			m.startForm(m.filtered[m.selected].ID)
			return m, m.formInput.Focus()
		case "d":
			if len(m.filtered) == 0 {
				return m, nil
			}
			m.mode = modeDeleteConfirm
			return m, nil
		case "/":
			m.mode = modeSearch
			m.searchInput.SetValue("")
			m.filter = ""
			m.filtered = m.connections
			m.selected = 0
			return m, m.searchInput.Focus()
		}
	}
	return m, nil
}

func (m *model) startForm(editID string) {
	m.formEditID = editID
	if editID != "" {
		c := m.filtered[m.selected]
		m.formValues[0] = c.Name
		m.formValues[1] = c.Host
		m.formValues[2] = c.User
		m.formValues[3] = portStr(c.Port)
		m.formValues[4] = c.IdentityFile
		m.formValues[5] = c.Password
		m.formValues[6] = c.Shortcut
		m.formValues[7] = c.Description
	} else {
		for i := range m.formValues {
			m.formValues[i] = ""
		}
		m.formValues[3] = "22"
	}
	m.formFocus = 0
	m.formInput.SetValue(m.formValues[0])
	m.formInput.CursorEnd()
	m.mode = modeForm
}

func portStr(p int) string {
	if p == 0 {
		return "22"
	}
	return strconv.Itoa(p)
}

func (m *model) submitForm() {
	port := 22
	if s := strings.TrimSpace(m.formValues[3]); s != "" {
		if p, err := strconv.Atoi(s); err == nil {
			port = p
		}
	}
	c := config.Connection{
		Name:         strings.TrimSpace(m.formValues[0]),
		Host:         strings.TrimSpace(m.formValues[1]),
		User:         strings.TrimSpace(m.formValues[2]),
		Port:         port,
		IdentityFile: strings.TrimSpace(m.formValues[4]),
		Password:     strings.TrimSpace(m.formValues[5]),
		Shortcut:     strings.TrimSpace(m.formValues[6]),
		Description:  strings.TrimSpace(m.formValues[7]),
	}
	if c.Name == "" || c.Host == "" || c.User == "" {
		return
	}
	if m.formEditID != "" {
		for i := range m.cfg.Connections {
			if m.cfg.Connections[i].ID == m.formEditID {
				c.ID = m.formEditID
				m.cfg.Connections[i] = c
				break
			}
		}
	} else {
		c.ID = config.NewID()
		m.cfg.Connections = append(m.cfg.Connections, c)
	}
	_ = config.Save(m.cfg)
	m.connections = m.cfg.Connections
	m.filtered = m.connections
	m.selected = 0
	for i, x := range m.connections {
		if x.ID == c.ID {
			m.selected = i
			break
		}
	}
}

func (m *model) deleteSelected() {
	if len(m.filtered) == 0 {
		return
	}
	id := m.filtered[m.selected].ID
	for i, c := range m.cfg.Connections {
		if c.ID == id {
			m.cfg.Connections = append(m.cfg.Connections[:i], m.cfg.Connections[i+1:]...)
			break
		}
	}
	_ = config.Save(m.cfg)
	m.connections = m.cfg.Connections
	m.filtered = m.filteredList()
	if m.selected >= len(m.filtered) && len(m.filtered) > 0 {
		m.selected = len(m.filtered) - 1
	} else if len(m.filtered) == 0 {
		m.selected = 0
	}
}

func (m model) View() string {
	if m.width == 0 {
		m.width = 80
	}

	switch m.mode {
	case modeSearch:
		return m.viewList(m.filtered, "  / "+m.searchInput.View()+"   [esc] back   [enter] connect")
	case modeForm:
		return m.viewForm()
	case modeDeleteConfirm:
		name := ""
		if len(m.filtered) > 0 {
			name = m.filtered[m.selected].Name
		}
		return m.viewList(m.filtered, dimStyle.Render("  Delete \""+name+"\"? [y/N]"))
	}

	return m.viewList(m.filtered, "  [enter] connect   [n] new   [e] edit   [d] delete   [/] search   [q] quit")
}

func (m model) viewList(conns []config.Connection, help string) string {
	header := fmt.Sprintf("  %-*s %-*s %-*s %-*s %-*s %-*s",
		colName, "NAME", colHost, "HOST", colUser, "USER", colPort, "PORT", colShortcut, "SHORTCUT", colDesc, "DESCRIPTION")
	divider := "  " + strings.Repeat("─", colName+colHost+colUser+colPort+colShortcut+colDesc+5)
	var body string
	for i, c := range conns {
		port := portStr(c.Port)
		shortcut := c.Shortcut
		if shortcut == "" {
			shortcut = "—"
		}
		line := fmt.Sprintf("  %-*s %-*s %-*s %-*s %-*s %s",
			colName, trunc(c.Name, colName), colHost, trunc(c.Host, colHost), colUser, trunc(c.User, colUser), colPort, port, colShortcut, shortcut, trunc(c.Description, colDesc))
		if i == m.selected {
			body += selectedStyle.Render(line) + "\n"
		} else {
			body += normalStyle.Render(line) + "\n"
		}
	}
	out := lipgloss.JoinVertical(lipgloss.Left,
		"╭─────────────────────────────────────────────────╮",
		"│  sshelf  🗂️   your connections, always at hand   │",
		"╰─────────────────────────────────────────────────╯",
		"",
		headerStyle.Render(header),
		divider,
		body,
		"",
		help,
	)
	if m.err != nil {
		out += "\n\n  error: " + m.err.Error()
	}
	return out
}

func (m model) viewForm() string {
	label := "New connection"
	if m.formEditID != "" {
		label = "Edit connection"
	}
	lines := []string{
		"╭─────────────────────────────────────────────────╮",
		"│  " + label + "                                      │",
		"╰─────────────────────────────────────────────────╯",
		"",
	}
	for i := 0; i < formFieldCount; i++ {
		cur := "  "
		if i == m.formFocus {
			cur = "▶ "
		}
		lines = append(lines, cur+formLabels[i]+":")
		if i == m.formFocus {
			lines = append(lines, "  "+m.formInput.View())
		} else {
			val := m.formValues[i]
			if val == "" {
				val = "(empty)"
			}
			lines = append(lines, dimStyle.Render("  "+trunc(val, 50)))
		}
		lines = append(lines, "")
	}
	lines = append(lines, "  [Tab/Enter] next   [Shift+Tab] prev   [Esc] cancel")
	out := lipgloss.JoinVertical(lipgloss.Left, lines...)
	if m.err != nil {
		out += "\n\n  error: " + m.err.Error()
	}
	return out
}

func trunc(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
