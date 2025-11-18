package repository

import (
	"clipman/internal/domain"
	"encoding/json"
	"os"
)

type JSONHistoryRepository struct {
	filename string
}

func NewJSONHistoryRepository(filename string) domain.HistoryRepository {
	return &JSONHistoryRepository{filename: filename}
}
func (r *JSONHistoryRepository) Save(items []*domain.ClipItem) error {
	file, err := os.Create(r.filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return json.NewEncoder(file).Encode(items)
}

func (r *JSONHistoryRepository) Load() ([]*domain.ClipItem, error) {
	file, err := os.Open(r.filename)
	if err != nil {
		if os.IsNotExist(err) {
			return []*domain.ClipItem{}, nil
		}
		return nil, err
	}
	defer file.Close()

	var items []*domain.ClipItem
	if err := json.NewDecoder(file).Decode(&items); err != nil {
		return nil, err
	}
	return items, nil
}
