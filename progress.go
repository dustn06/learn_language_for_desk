package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var errInvalidProgress = errors.New("progress values must not be negative")

type learnerProgress struct {
	Language        string    `json:"language"`
	Completed       int       `json:"completedLessons"`
	CorrectAnswers  int       `json:"correctAnswers"`
	StudyMinutes    int       `json:"studyMinutes"`
	StreakDays      int       `json:"streakDays"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type progressStore struct {
	mu   sync.RWMutex
	path string
	data map[string]learnerProgress
}

func newProgressStore(path string) (*progressStore, error) {
	store := &progressStore{path: path, data: make(map[string]learnerProgress)}
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read progress file: %w", err)
	}
	if err := json.Unmarshal(contents, &store.data); err != nil {
		return nil, fmt.Errorf("decode progress file: %w", err)
	}
	if store.data == nil {
		store.data = make(map[string]learnerProgress)
	}
	return store, nil
}

func (s *progressStore) get(languageCode string) learnerProgress {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.data[languageCode]
	if !ok {
		value = learnerProgress{Language: languageCode}
	}
	return value
}

func (s *progressStore) put(value learnerProgress) error {
	if value.Completed < 0 || value.CorrectAnswers < 0 || value.StudyMinutes < 0 || value.StreakDays < 0 {
		return errInvalidProgress
	}
	value.UpdatedAt = time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	previous, existed := s.data[value.Language]
	s.data[value.Language] = value
	if err := s.persistLocked(); err != nil {
		if existed {
			s.data[value.Language] = previous
		} else {
			delete(s.data, value.Language)
		}
		return err
	}
	return nil
}

func (s *progressStore) persistLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create progress directory: %w", err)
	}
	contents, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode progress: %w", err)
	}
	temporary := s.path + ".tmp"
	if err := os.WriteFile(temporary, contents, 0o600); err != nil {
		return fmt.Errorf("write temporary progress file: %w", err)
	}
	if err := os.Rename(temporary, s.path); err != nil {
		_ = os.Remove(temporary)
		return fmt.Errorf("replace progress file: %w", err)
	}
	return nil
}
