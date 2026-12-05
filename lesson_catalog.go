package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const maxLessonPackBytes = 4 << 20

type lessonCatalog struct {
	byID map[string]lesson
}

// newLessonCatalog reads an optional lesson pack; an empty path uses the
// built-in sample lesson. The same JSON contract is used by tools/import_lessons.py
// and tools/lessoncheck, so lesson content is validated before serving.
func newLessonCatalog(path string) (*lessonCatalog, error) {
	items := []lesson{demoLesson()}
	if path != "" {
		file, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("open lesson pack: %w", err)
		}
		defer file.Close()
		decoder := json.NewDecoder(io.LimitReader(file, maxLessonPackBytes+1))
		decoder.DisallowUnknownFields()
		items = nil
		if err := decoder.Decode(&items); err != nil {
			return nil, fmt.Errorf("decode lesson pack: %w", err)
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			return nil, errors.New("lesson pack must contain exactly one JSON array")
		}
	}

	catalog := &lessonCatalog{byID: make(map[string]lesson, len(items))}
	for _, item := range items {
		if err := validateLesson(item); err != nil {
			return nil, fmt.Errorf("lesson %q: %w", item.ID, err)
		}
		if _, duplicate := catalog.byID[item.ID]; duplicate {
			return nil, fmt.Errorf("duplicate lesson id %q", item.ID)
		}
		catalog.byID[item.ID] = item
	}
	if len(catalog.byID) == 0 {
		return nil, errors.New("lesson pack must contain at least one lesson")
	}
	return catalog, nil
}

func validateLesson(item lesson) error {
	if strings.TrimSpace(item.ID) == "" || strings.TrimSpace(item.Title) == "" {
		return errors.New("id and title are required")
	}
	if _, ok := findLanguage(normalizeLanguage(item.Language)); !ok {
		return fmt.Errorf("unsupported language %q", item.Language)
	}
	if len(item.Questions) == 0 {
		return errors.New("at least one question is required")
	}
	seen := make(map[string]bool, len(item.Questions))
	for _, q := range item.Questions {
		if strings.TrimSpace(q.ID) == "" || seen[q.ID] {
			return fmt.Errorf("question IDs must be non-empty and unique: %q", q.ID)
		}
		seen[q.ID] = true
		switch q.Type {
		case "vocab", "blank", "listen":
			if len(q.Options) != 4 || q.Answer < 0 || q.Answer >= len(q.Options) {
				return fmt.Errorf("question %q must have four options and a valid answer index", q.ID)
			}
		case "write":
			if len(q.Accepted) == 0 {
				return fmt.Errorf("writing question %q must have an accepted answer", q.ID)
			}
		default:
			return fmt.Errorf("question %q has unsupported type %q", q.ID, q.Type)
		}
	}
	return nil
}

func (c *lessonCatalog) forLanguage(code string) []lesson {
	result := make([]lesson, 0)
	for _, item := range c.byID {
		if item.Language == code {
			result = append(result, item)
		}
	}
	return result
}

func (c *lessonCatalog) get(id, code string) (lesson, bool) {
	item, ok := c.byID[id]
	return item, ok && item.Language == code
}
