package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"gostudy-notes/models"
	"gostudy-notes/views"
)

// AppState represents the current state of the application
type AppState int

const (
	ListView AppState = iota
	EditorView
)

// MainModel represents the main application model
type MainModel struct {
	state      AppState
	listModel  views.ListModel
	editorModel views.EditorModel
	width      int
	height     int
}

// NewMainModel creates a new main model
func NewMainModel() MainModel {
	return MainModel{
		state:     ListView,
		listModel: views.NewListModel(),
	}
}

// Init initializes the main model
func (m MainModel) Init() tea.Cmd {
	return m.listModel.Init()
}

// Update handles messages and updates the model
func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		
		// Forward to current view
		switch m.state {
		case ListView:
			updatedModel, cmd := m.listModel.Update(msg)
			m.listModel = updatedModel.(views.ListModel)
			return m, cmd
		case EditorView:
			updatedModel, cmd := m.editorModel.Update(msg)
			m.editorModel = updatedModel.(views.EditorModel)
			return m, cmd
		}

	case tea.KeyMsg:
		// Handle global key bindings
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}

		// Handle view-specific key bindings
		switch m.state {
		case ListView:
			switch msg.String() {
			case "n":
				// Switch to editor for new note
				m.state = EditorView
				m.editorModel = views.NewEditorModel(nil)
				return m, m.editorModel.Init()
			case "e":
				// Switch to editor for editing selected note
				if len(m.listModel.GetNotes()) > 0 {
					selectedNote := m.listModel.GetSelectedNote()
					if selectedNote != nil {
						m.state = EditorView
						m.editorModel = views.NewEditorModel(selectedNote)
						return m, m.editorModel.Init()
					}
				}
				fallthrough
			default:
				updatedModel, cmd := m.listModel.Update(msg)
				m.listModel = updatedModel.(views.ListModel)
				return m, cmd
			}

		case EditorView:
			switch msg.String() {
			case "esc":
				// Return to list view
				m.state = ListView
				return m, m.listModel.Init() // Refresh the list
			default:
				updatedModel, cmd := m.editorModel.Update(msg)
				m.editorModel = updatedModel.(views.EditorModel)
				
				// Check if note was saved and return to list
				if cmd != nil {
					return m, tea.Batch(cmd, func() tea.Msg {
						// After save, return to list view
						m.state = ListView
						return tea.WindowSizeMsg{Width: m.width, Height: m.height}
					})
				}
				return m, cmd
			}
		}

	default:
		// Forward other messages to current view
		switch m.state {
		case ListView:
			updatedModel, cmd := m.listModel.Update(msg)
			m.listModel = updatedModel.(views.ListModel)
			return m, cmd
		case EditorView:
			updatedModel, cmd := m.editorModel.Update(msg)
			m.editorModel = updatedModel.(views.EditorModel)
			return m, cmd
		}
	}

	return m, nil
}

// View renders the current view
func (m MainModel) View() string {
	switch m.state {
	case ListView:
		return m.listModel.View()
	case EditorView:
		return m.editorModel.View()
	default:
		return "Unknown view"
	}
}

func main() {
	// Initialize database
	if err := models.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer models.CloseDB()

	// Create and run the Bubble Tea program
	p := tea.NewProgram(
		NewMainModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
		os.Exit(1)
	}
}