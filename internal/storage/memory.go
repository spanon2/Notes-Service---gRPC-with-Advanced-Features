package storage

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Note struct {
	ID        string
	Title     string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Storage interface {
	CreateNote(title, content string) (*Note, error)
	GetNote(id string) (*Note, error)
	DeleteNote(id string) error
	ListNotes() ([]*Note, error)
}

type MemoryStorage struct {
	mu    sync.RWMutex
	notes map[string]*Note
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		notes: make(map[string]*Note),
	}
}

func (s *MemoryStorage) CreateNote(title, content string) (*Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New().String()
	now := time.Now()
	note := &Note{
		ID:        id,
		Title:     title,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.notes[id] = note
	return note, nil
}

func (s *MemoryStorage) GetNote(id string) (*Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	note, exists := s.notes[id]
	if !exists {
		return nil, ErrNoteNotFound
	}
	return note, nil
}

func (s *MemoryStorage) DeleteNote(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.notes[id]; !exists {
		return ErrNoteNotFound
	}

	delete(s.notes, id)
	return nil
}

func (s *MemoryStorage) ListNotes() ([]*Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	notes := make([]*Note, 0, len(s.notes))
	for _, note := range s.notes {
		notes = append(notes, note)
	}
	return notes, nil
}

var ErrNoteNotFound = errors.New("note not found")

var _ Storage = (*MemoryStorage)(nil)
