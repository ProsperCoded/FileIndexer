package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Styles struct {
	BorderColor    lipgloss.Color
	InputField     lipgloss.Style
	Title          lipgloss.Style
	Result         lipgloss.Style
	Highlight      lipgloss.Style
	Stats          lipgloss.Style
}

func DefaultStyles() *Styles {
	s := new(Styles)
	s.BorderColor = lipgloss.Color("36")
	s.InputField = lipgloss.NewStyle().BorderForeground(s.BorderColor).BorderStyle(lipgloss.NormalBorder()).Padding(1).Width(80)
	s.Title = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1)
	s.Result = lipgloss.NewStyle().Foreground(lipgloss.Color("86")).MarginLeft(2)
	s.Highlight = lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true)
	s.Stats = lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Italic(true)
	return s
}

type FileSearchModel struct {
	styles          *Styles
	patternInput    textinput.Model
	directoryInput  textinput.Model
	focusedInput    int // 0 for pattern, 1 for directory
	results         []string
	selectedIndex   int // Index of selected result
	resultsMutex    sync.Mutex
	searching       bool
	totalFiles      int
	width           int
	height          int
	maxResults      int
	cancelSearch    chan bool
}

type searchCompleteMsg struct{}
type newResultMsg struct {
	path string
}
type batchResultsMsg struct {
	results []string
}

func NewFileSearchModel() *FileSearchModel {
	m := &FileSearchModel{
		styles:       DefaultStyles(),
		results:      []string{},
		maxResults:   50,
		cancelSearch: make(chan bool, 1),
	}

	// Pattern input
	m.patternInput = textinput.New()
	m.patternInput.Placeholder = "Type search pattern..."
	m.patternInput.Focus()
	m.patternInput.CharLimit = 100
	m.patternInput.Width = 80

	// Directory input
	m.directoryInput = textinput.New()
	m.directoryInput.Placeholder = "."
	m.directoryInput.CharLimit = 200
	m.directoryInput.Width = 80

	currentDir, _ := os.Getwd()
	m.directoryInput.SetValue(currentDir)

	return m
}

func (m *FileSearchModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m *FileSearchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "up", "k":
			if m.selectedIndex > 0 {
				m.selectedIndex--
			}
			return m, nil

		case "down", "j":
			m.resultsMutex.Lock()
			maxIdx := len(m.results) - 1
			m.resultsMutex.Unlock()
			if m.selectedIndex < maxIdx {
				m.selectedIndex++
			}
			return m, nil

		case "enter":
			m.resultsMutex.Lock()
			if m.selectedIndex >= 0 && m.selectedIndex < len(m.results) {
				filePath := m.results[m.selectedIndex]
				m.resultsMutex.Unlock()
				return m, openFile(filePath)
			}
			m.resultsMutex.Unlock()
			return m, nil

		case "tab":
			// Switch focus between inputs
			if m.focusedInput == 0 {
				m.focusedInput = 1
				m.patternInput.Blur()
				m.directoryInput.Focus()
			} else {
				m.focusedInput = 0
				m.directoryInput.Blur()
				m.patternInput.Focus()
			}
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case batchResultsMsg:
		m.resultsMutex.Lock()
		m.results = msg.results
		if len(m.results) > m.maxResults {
			m.results = m.results[:m.maxResults]
		}
		m.selectedIndex = 0 // Reset selection to first result
		m.searching = false
		m.resultsMutex.Unlock()
		return m, nil

	case newResultMsg:
		m.resultsMutex.Lock()
		if len(m.results) < m.maxResults {
			m.results = append(m.results, msg.path)
		}
		m.resultsMutex.Unlock()
		return m, nil

	case searchCompleteMsg:
		m.searching = false
		return m, nil
	}

	// Update the focused input
	if m.focusedInput == 0 {
		oldValue := m.patternInput.Value()
		m.patternInput, cmd = m.patternInput.Update(msg)
		// If pattern changed, trigger new search
		if oldValue != m.patternInput.Value() {
			return m, tea.Batch(cmd, m.startSearch())
		}
	} else {
		oldValue := m.directoryInput.Value()
		m.directoryInput, cmd = m.directoryInput.Update(msg)
		// If directory changed, trigger new search
		if oldValue != m.directoryInput.Value() && m.patternInput.Value() != "" {
			return m, tea.Batch(cmd, m.startSearch())
		}
	}

	return m, cmd
}

func (m *FileSearchModel) startSearch() tea.Cmd {
	pattern := m.patternInput.Value()
	directory := m.directoryInput.Value()

	if pattern == "" {
		m.resultsMutex.Lock()
		m.results = []string{}
		m.resultsMutex.Unlock()
		return nil
	}

	if directory == "" {
		directory = "."
	}

	// Cancel any ongoing search
	if m.searching {
		select {
		case m.cancelSearch <- true:
		default:
		}
	}

	// Clear previous results
	m.resultsMutex.Lock()
	m.results = []string{}
	m.selectedIndex = 0
	m.searching = true
	m.resultsMutex.Unlock()

	return func() tea.Msg {
		resultsChan := make(chan string, 100)
		var wg sync.WaitGroup

		wg.Add(1)
		go WalkConcurrent(directory, pattern, resultsChan, &wg)

		// Collect all results first
		var allResults []string
		for path := range resultsChan {
			select {
			case <-m.cancelSearch:
				return searchCompleteMsg{}
			default:
				allResults = append(allResults, path)
			}
		}

		wg.Wait()

		// Return batch results message
		return batchResultsMsg{results: allResults}
	}
}

func (m *FileSearchModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(m.styles.Title.Render("🔍 File Indexer & Search"))
	b.WriteString("\n\n")

	// Pattern input
	if m.focusedInput == 0 {
		b.WriteString(m.styles.InputField.Render(m.patternInput.View()))
	} else {
		b.WriteString(m.patternInput.View())
	}
	b.WriteString("\n")

	// Directory input
	b.WriteString("\nSearch Directory:\n")
	if m.focusedInput == 1 {
		b.WriteString(m.styles.InputField.Render(m.directoryInput.View()))
	} else {
		b.WriteString(m.directoryInput.View())
	}
	b.WriteString("\n\n")

	// Stats
	m.resultsMutex.Lock()
	resultCount := len(m.results)
	results := make([]string, len(m.results))
	copy(results, m.results)
	m.resultsMutex.Unlock()

	if m.searching {
		b.WriteString(m.styles.Stats.Render(fmt.Sprintf("Searching... Found %d files so far", resultCount)))
	} else if m.patternInput.Value() != "" {
		b.WriteString(m.styles.Stats.Render(fmt.Sprintf("Found %d files", resultCount)))
	}
	b.WriteString("\n\n")

	// Results
	if len(results) > 0 {
		b.WriteString(m.styles.Highlight.Render("Results:"))
		b.WriteString("\n")
		displayLimit := m.maxResults
		if m.height > 0 && m.height-15 < displayLimit {
			displayLimit = m.height - 15
			if displayLimit < 5 {
				displayLimit = 5
			}
		}
		for i, result := range results {
			if i >= displayLimit {
				b.WriteString(m.styles.Stats.Render(fmt.Sprintf("\n... and %d more", len(results)-displayLimit)))
				break
			}
			// Highlight selected result
			if i == m.selectedIndex {
				b.WriteString(m.styles.Highlight.Render("→ " + result))
			} else {
				b.WriteString(m.styles.Result.Render("  " + result))
			}
			b.WriteString("\n")
		}
	} else if m.patternInput.Value() != "" && !m.searching {
		b.WriteString(m.styles.Stats.Render("No files found"))
		b.WriteString("\n")
	}

	// Help
	b.WriteString("\n")
	b.WriteString(m.styles.Stats.Render("↑/↓: Navigate | Enter: Open | Tab: Switch fields | Esc: Quit"))

	return b.String()
}

// openFile opens a file with the system's default application
func openFile(path string) tea.Cmd {
	return func() tea.Msg {
		var cmd *exec.Cmd
		// Windows uses 'start', but we need to use 'cmd /c start' to handle paths with spaces
		cmd = exec.Command("cmd", "/c", "start", "", path)
		
		err := cmd.Start()
		if err != nil {
			fmt.Printf("Error opening file: %v\n", err)
		}
		return nil
	}
}