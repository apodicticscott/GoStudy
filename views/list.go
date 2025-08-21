package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gostudy-notes/models"
)

// ListModel represents the note list view
type ListModel struct {
	notes    []models.Note
	cursor   int
	selected map[int]struct{}
	width    int
	height   int
	err      error
}

// NewListModel creates a new list model
func NewListModel() ListModel {
	return ListModel{
		selected: make(map[int]struct{}),
	}
}

// Init initializes the list model
func (m ListModel) Init() tea.Cmd {
	return m.loadNotes
}

// loadNotes loads all notes from the database
func (m ListModel) loadNotes() tea.Msg {
	notes, err := models.GetAllNotes()
	if err != nil {
		return errMsg{err}
	}
	return notesLoadedMsg{notes}
}

// Update handles messages and updates the model
func (m ListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.notes)-1 {
				m.cursor++
			}

		case "enter", " ":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}

		case "n":
			// TODO: Switch to editor view for new note
			return m, nil

		case "e":
			// TODO: Switch to editor view for editing selected note
			return m, nil

		case "d":
			// Delete selected note
			if len(m.notes) > 0 && m.cursor < len(m.notes) {
				noteID := m.notes[m.cursor].ID
				return m, func() tea.Msg {
					err := models.DeleteNote(noteID)
					if err != nil {
						return errMsg{err}
					}
					return m.loadNotes()
				}
			}

		case "r":
			// Refresh notes list
			return m, m.loadNotes
		}

	case notesLoadedMsg:
		m.notes = msg.notes
		if m.cursor >= len(m.notes) {
			m.cursor = len(m.notes) - 1
		}
		if m.cursor < 0 {
			m.cursor = 0
		}

	case errMsg:
		m.err = msg.err
	}

	return m, nil
}

// View renders the list view
func (m ListModel) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nPress 'q' to quit.", m.err)
	}

	if len(m.notes) == 0 {
		return "No notes found.\n\nPress 'n' to create a new note, 'q' to quit."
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

	b.WriteString(headerStyle.Render("📝 GoStudy Notes"))
	b.WriteString("\n\n")

	// Notes list
	for i, note := range m.notes {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		checked := " "
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		// Style for selected item
		itemStyle := lipgloss.NewStyle()
		if m.cursor == i {
			itemStyle = itemStyle.Foreground(lipgloss.Color("#FF75B7"))
		}

		// Truncate title if too long
		title := note.Title
		if len(title) > 50 {
			title = title[:47] + "..."
		}

		// Format creation date
		dateStr := note.CreatedAt.Format("2006-01-02 15:04")

		line := fmt.Sprintf("%s [%s] %s (%s)", cursor, checked, title, dateStr)
		b.WriteString(itemStyle.Render(line))
		b.WriteString("\n")
	}

	// Footer with help
	b.WriteString("\n")
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#626262"))
	help := "↑/k up • ↓/j down • enter/space select • n new • e edit • d delete • r refresh • q quit"
	b.WriteString(helpStyle.Render(help))

	return b.String()
}

// GetNotes returns the current notes list
func (m ListModel) GetNotes() []models.Note {
	return m.notes
}

// GetSelectedNote returns the currently selected note
func (m ListModel) GetSelectedNote() *models.Note {
	if len(m.notes) == 0 || m.cursor < 0 || m.cursor >= len(m.notes) {
		return nil
	}
	return &m.notes[m.cursor]
}

// Message types
type notesLoadedMsg struct {
	notes []models.Note
}

type errMsg struct {
	err error
}