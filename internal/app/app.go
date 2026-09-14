package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iKennas/tui-fm/internal/fm"
)

type mode int

const (
	modeBrowse mode = iota
	modeSearch
	modeRename
)

// Model is the bubbletea application state.
type Model struct {
	cwd       string
	allEntries []fm.Entry
	entries   []fm.Entry
	cursor    int
	width     int
	height    int
	preview   string
	mode      mode
	search    textinput.Model
	rename    textinput.Model
	selected  map[int]bool
	renamePlan fm.BulkRenamePlan
	err       error
}

// NewModel creates a file manager rooted at path.
func NewModel(path string) Model {
	if path == "" {
		path, _ = os.Getwd()
	}
	si := textinput.New()
	si.Placeholder = "filter..."
	ri := textinput.New()
	ri.Placeholder = "find|replace e.g. .txt|.md"
	return Model{
		cwd:      path,
		search:   si,
		rename:   ri,
		selected: make(map[int]bool),
	}
}

func (m Model) Init() tea.Cmd { return m.loadDir }

type dirLoadedMsg struct {
	entries []fm.Entry
	err     error
}

func (m Model) loadDir() tea.Msg {
	entries, err := fm.ListDir(m.cwd)
	return dirLoadedMsg{entries: entries, err: err}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch m.mode {
		case modeSearch:
			return m.updateSearch(msg)
		case modeRename:
			return m.updateRename(msg)
		default:
			return m.updateBrowse(msg)
		}
	case dirLoadedMsg:
		m.allEntries = msg.entries
		m.entries = msg.entries
		m.err = msg.err
		m.cursor = 0
		m.preview = ""
		m.selected = make(map[int]bool)
		return m, m.updatePreviewCmd()
	case previewMsg:
		m.preview = string(msg)
	}
	return m, nil
}

func (m Model) updateBrowse(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, m.updatePreviewCmd()
	case "down", "j":
		if m.cursor < len(m.entries)-1 {
			m.cursor++
		}
		return m, m.updatePreviewCmd()
	case "enter", "l":
		if len(m.entries) == 0 {
			return m, nil
		}
		e := m.entries[m.cursor]
		full := filepath.Join(m.cwd, e.Name)
		if e.IsDir {
			m.cwd = full
			return m, m.loadDir
		}
		return m, m.updatePreviewCmd()
	case "h", "backspace":
		if m.cwd == string(filepath.Separator) || m.cwd == filepath.VolumeName(m.cwd)+"\\" {
			return m, nil
		}
		m.cwd = fm.ParentDir(m.cwd)
		return m, m.loadDir
	case "/":
		m.mode = modeSearch
		m.search.Focus()
		m.search.SetValue("")
		return m, textinput.Blink
	case " ":
		m.selected[m.cursor] = !m.selected[m.cursor]
		return m, nil
	case "r":
		m.mode = modeRename
		m.rename.Focus()
		m.rename.SetValue("")
		return m, textinput.Blink
	}
	return m, nil
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeBrowse
		m.search.Blur()
		return m, nil
	case "enter":
		m.mode = modeBrowse
		m.search.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	m.entries = fm.FilterEntries(m.allEntries, m.search.Value())
	if m.cursor >= len(m.entries) {
		m.cursor = max(0, len(m.entries)-1)
	}
	return m, cmd
}

func (m Model) updateRename(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeBrowse
		m.rename.Blur()
		return m, m.loadDir
	case "enter":
		parts := strings.SplitN(m.rename.Value(), "|", 2)
		m.renamePlan.Find = parts[0]
		if len(parts) > 1 {
			m.renamePlan.Replace = parts[1]
		}
		for idx := range m.selected {
			if idx >= len(m.entries) {
				continue
			}
			old := m.entries[idx].Name
			newName := m.renamePlan.Apply(old)
			_ = os.Rename(filepath.Join(m.cwd, old), filepath.Join(m.cwd, newName))
		}
		m.mode = modeBrowse
		m.rename.Blur()
		return m, m.loadDir
	}
	var cmd tea.Cmd
	m.rename, cmd = m.rename.Update(msg)
	return m, cmd
}

type previewMsg string

func (m Model) updatePreviewCmd() tea.Cmd {
	return func() tea.Msg {
		if len(m.entries) == 0 {
			return previewMsg("")
		}
		e := m.entries[m.cursor]
		full := filepath.Join(m.cwd, e.Name)
		if e.IsDir {
			return previewMsg("[directory]")
		}
		text, err := fm.PreviewFile(full, 4096)
		if err != nil {
			return previewMsg(fmt.Sprintf("error: %v", err))
		}
		return previewMsg(text)
	}
}

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("error: %v\n", m.err)
	}

	leftW := m.width/2 - 2
	rightW := m.width - leftW - 4
	if leftW < 20 {
		leftW = 20
	}

	pane := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	header := lipgloss.NewStyle().Bold(true).Render(m.cwd)

	var list strings.Builder
	for i, e := range m.entries {
		line := e.Name
		if e.IsDir {
			line = line + "/"
		}
		marker := "  "
		if m.selected[i] {
			marker = "* "
		}
		if i == m.cursor {
			line = lipgloss.NewStyle().Reverse(true).Render("> "+marker+line) + "\n"
		} else {
			line = "  " + marker + line + "\n"
		}
		list.WriteString(line)
	}

	help := "j/k:nav  l/enter:open  h:up  /:search  space:select  r:rename  q:quit"
	if m.mode == modeSearch {
		help = m.search.View()
	}
	if m.mode == modeRename {
		help = "rename find|replace: " + m.rename.View()
	}

	left := pane.Width(leftW).Height(m.height - 4).Render(header + "\n" + list.String())
	right := pane.Width(rightW).Height(m.height - 4).Render(string(m.preview))
	footer := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(help)

	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top, left, right),
		footer,
	)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
