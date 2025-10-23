package components

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// TabModel represents the tab navigation component
type TabModel struct {
	Tabs         []string
	ActiveTab    int
	
	// Styles
	activeTabStyle   lipgloss.Style
	inactiveTabStyle lipgloss.Style
	tabGapStyle      lipgloss.Style
}

// NewTabModel creates a new tab model
func NewTabModel(tabs []string) TabModel {
	activeTabStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 2).
		MarginRight(1)
	
	inactiveTabStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666")).
		Background(lipgloss.Color("#1A1A1A")).
		Padding(0, 2).
		MarginRight(1)
	
	tabGapStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#1A1A1A")).
		Padding(0, 1)

	return TabModel{
		Tabs:             tabs,
		ActiveTab:        0,
		activeTabStyle:   activeTabStyle,
		inactiveTabStyle: inactiveTabStyle,
		tabGapStyle:      tabGapStyle,
	}
}

// NextTab moves to the next tab
func (m *TabModel) NextTab() {
	m.ActiveTab = (m.ActiveTab + 1) % len(m.Tabs)
}

// PrevTab moves to the previous tab
func (m *TabModel) PrevTab() {
	m.ActiveTab--
	if m.ActiveTab < 0 {
		m.ActiveTab = len(m.Tabs) - 1
	}
}

// SetActiveTab sets the active tab by index
func (m *TabModel) SetActiveTab(index int) {
	if index >= 0 && index < len(m.Tabs) {
		m.ActiveTab = index
	}
}

// Update handles update messages
func (m TabModel) Update(msg tea.Msg) (TabModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "right", "l":
			m.NextTab()
			return m, func() tea.Msg { return TabChangedMsg{Tab: m.ActiveTab} }
		case "shift+tab", "left", "h":
			m.PrevTab()
			return m, func() tea.Msg { return TabChangedMsg{Tab: m.ActiveTab} }
		case "1":
			m.SetActiveTab(0)
			return m, func() tea.Msg { return TabChangedMsg{Tab: m.ActiveTab} }
		case "2":
			m.SetActiveTab(1)
			return m, func() tea.Msg { return TabChangedMsg{Tab: m.ActiveTab} }
		case "3":
			m.SetActiveTab(2)
			return m, func() tea.Msg { return TabChangedMsg{Tab: m.ActiveTab} }
		}
	}
	return m, nil
}

// View renders the tab bar
func (m TabModel) View() string {
	var tabs []string
	
	for i, tab := range m.Tabs {
		if i == m.ActiveTab {
			tabs = append(tabs, m.activeTabStyle.Render(tab))
		} else {
			tabs = append(tabs, m.inactiveTabStyle.Render(tab))
		}
	}
	
	// Add tab numbers hint
	hint := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666")).
		Padding(0, 2).
		Render("(1-3 to switch)")
	
	tabBar := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	return lipgloss.JoinHorizontal(lipgloss.Top, tabBar, hint) + "\n"
}

// TabChangedMsg is emitted when the active tab changes
type TabChangedMsg struct {
	Tab int
}
