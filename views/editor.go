package views

import (
	"fmt"
	"strings"

	"gostudy-notes/models"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// EditorModel represents the note editor view
type EditorModel struct {
	note     *models.Note
	title    string
	content  string
	focused  string // "title" or "content"
	width    int
	height   int
	err      error
	isNew    bool
}

// NewEditorModel creates a new editor model
func NewEditorModel(note *models.Note) EditorModel {
	m := EditorModel{
		focused: "title",
		isNew:   note == nil,
	}

	if note != nil {
		m.note = note
		m.title = note.Title
		m.content = note.Content
	} else {
		m.title = ""
		m.content = ""
	}

	return m
}

// Init initializes the editor model
func (m EditorModel) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m EditorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "esc":
			// TODO: Return to list view
			return m, nil

		case "tab":
			// Switch focus between title and content
			if m.focused == "title" {
				m.focused = "content"
			} else {
				m.focused = "title"
			}

		case "ctrl+s":
			// Save note
			return m, m.saveNote

		case "backspace":
			if m.focused == "title" && len(m.title) > 0 {
				m.title = m.title[:len(m.title)-1]
			} else if m.focused == "content" && len(m.content) > 0 {
				m.content = m.content[:len(m.content)-1]
			}

		case "enter":
			if m.focused == "content" {
				m.content += "\n"
			}

		default:
			// Handle regular character input
			if len(msg.String()) == 1 {
				switch m.focused {
				case "title":
					m.title += msg.String()
				case "content":
					m.content += msg.String()
				}
			}
		}

	case noteSavedMsg:
		// TODO: Return to list view after saving
		return m, nil

	case errMsg:
		m.err = msg.err
	}

	return m, nil
}

// saveNote saves the current note
func (m EditorModel) saveNote() tea.Msg {
	if strings.TrimSpace(m.title) == "" {
		return errMsg{fmt.Errorf("title cannot be empty")}
	}

	var err error
	if m.isNew {
		_, err = models.CreateNote(m.title, m.content)
	} else {
		_, err = models.UpdateNote(m.note.ID, m.title, m.content)
	}

	if err != nil {
		return errMsg{err}
	}

	return noteSavedMsg{}
}

// View renders the editor view
func (m EditorModel) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nPress 'esc' to go back, 'ctrl+c' to quit.", m.err)
	}

	var b strings.Builder

	// Header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		PaddingTop(0).
		PaddingBottom(0).
		PaddingLeft(1).
		PaddingRight(1)

	headerText := "✏️  Edit Note"
	if m.isNew {
		headerText = "📝 New Note"
	}
	b.WriteString(headerStyle.Render(headerText))
	b.WriteString("\n\n")

	// Title input
	titleStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1)

	if m.focused == "title" {
		titleStyle = titleStyle.BorderForeground(lipgloss.Color("#FF75B7"))
	} else {
		titleStyle = titleStyle.BorderForeground(lipgloss.Color("#626262"))
	}

	titleLabel := "Title:"
	if m.focused == "title" {
		titleLabel += " (focused)"
	}
	b.WriteString(titleLabel + "\n")

	titleDisplay := m.title
	if m.focused == "title" {
		titleDisplay += "█" // cursor
	}
	b.WriteString(titleStyle.Render(titleDisplay))
	b.WriteString("\n\n")

	// Content input
	contentStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(1).
		Height(10).
		Width(60)

	if m.focused == "content" {
		contentStyle = contentStyle.BorderForeground(lipgloss.Color("#FF75B7"))
	} else {
		contentStyle = contentStyle.BorderForeground(lipgloss.Color("#626262"))
	}

	contentLabel := "Content:"
	if m.focused == "content" {
		contentLabel += " (focused)"
	}
	b.WriteString(contentLabel + "\n")

	contentDisplay := m.content
	if m.focused == "content" {
		contentDisplay += "█" // cursor
	}
	b.WriteString(contentStyle.Render(contentDisplay))
	b.WriteString("\n\n")

	// Footer with help
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#626262"))
	help := "tab switch focus • ctrl+s save • esc back • ctrl+c quit"
	b.WriteString(helpStyle.Render(help))

	return b.String()
}

// Message types
type noteSavedMsg struct{}
