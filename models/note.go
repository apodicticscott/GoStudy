package models

import (
	"database/sql"
	"time"
)

// Note represents a note in the database
type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GetAllNotes retrieves all notes from the database
func GetAllNotes() ([]Note, error) {
	query := `SELECT id, title, content, created_at, updated_at FROM notes ORDER BY updated_at DESC`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var note Note
		err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt, &note.UpdatedAt)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}

	return notes, nil
}

// GetNoteByID retrieves a specific note by its ID
func GetNoteByID(id int) (*Note, error) {
	query := `SELECT id, title, content, created_at, updated_at FROM notes WHERE id = ?`
	row := DB.QueryRow(query, id)

	var note Note
	err := row.Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &note, nil
}

// CreateNote creates a new note in the database
func CreateNote(title, content string) (*Note, error) {
	query := `INSERT INTO notes (title, content) VALUES (?, ?)`
	result, err := DB.Exec(query, title, content)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return GetNoteByID(int(id))
}

// UpdateNote updates an existing note
func UpdateNote(id int, title, content string) (*Note, error) {
	query := `UPDATE notes SET title = ?, content = ? WHERE id = ?`
	_, err := DB.Exec(query, title, content, id)
	if err != nil {
		return nil, err
	}

	return GetNoteByID(id)
}

// DeleteNote deletes a note by its ID
func DeleteNote(id int) error {
	query := `DELETE FROM notes WHERE id = ?`
	_, err := DB.Exec(query, id)
	return err
}

// SearchNotes searches for notes containing the given query in title or content
func SearchNotes(searchQuery string) ([]Note, error) {
	query := `SELECT id, title, content, created_at, updated_at FROM notes 
			  WHERE title LIKE ? OR content LIKE ? 
			  ORDER BY updated_at DESC`
	
	searchPattern := "%" + searchQuery + "%"
	rows, err := DB.Query(query, searchPattern, searchPattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var note Note
		err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt, &note.UpdatedAt)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}

	return notes, nil
}