package service

import (
	"context"

	"github.com/your-username/notes-service/gen/notes"
	"github.com/your-username/notes-service/internal/storage"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type NotesService struct {
	storage storage.Storage
	notes.UnimplementedNotesServiceServer
}

func NewNotesService(storage storage.Storage) *NotesService {
	return &NotesService{
		storage: storage,
	}
}

func (s *NotesService) CreateNote(ctx context.Context, req *notes.CreateNoteRequest) (*notes.NoteResponse, error) {
	note, err := s.storage.CreateNote(req.Title, req.Content)
	if err != nil {
		return nil, err
	}

	return &notes.NoteResponse{
		Id:        note.ID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: timestamppb.New(note.CreatedAt),
		UpdatedAt: timestamppb.New(note.UpdatedAt),
	}, nil
}

func (s *NotesService) GetNote(ctx context.Context, req *notes.GetNoteRequest) (*notes.NoteResponse, error) {
	note, err := s.storage.GetNote(req.Id)
	if err != nil {
		return nil, err
	}

	return &notes.NoteResponse{
		Id:        note.ID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: timestamppb.New(note.CreatedAt),
		UpdatedAt: timestamppb.New(note.UpdatedAt),
	}, nil
}

func (s *NotesService) DeleteNote(ctx context.Context, req *notes.DeleteNoteRequest) (*notes.DeleteNoteResponse, error) {
	err := s.storage.DeleteNote(req.Id)
	if err != nil {
		return nil, err
	}

	return &notes.DeleteNoteResponse{
		Success: true,
	}, nil
}

func (s *NotesService) ListNotes(ctx context.Context, req *notes.ListNotesRequest) (*notes.ListNotesResponse, error) {
	storageNotes, err := s.storage.ListNotes()
	if err != nil {
		return nil, err
	}

	responseNotes := make([]*notes.NoteResponse, 0, len(storageNotes))
	for _, note := range storageNotes {
		responseNotes = append(responseNotes, &notes.NoteResponse{
			Id:        note.ID,
			Title:     note.Title,
			Content:   note.Content,
			CreatedAt: timestamppb.New(note.CreatedAt),
			UpdatedAt: timestamppb.New(note.UpdatedAt),
		})
	}

	return &notes.ListNotesResponse{
		Notes: responseNotes,
	}, nil
}
