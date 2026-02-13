package repository

import (
	"encoding/json"
	"strings"

	"app/internal/models"
	"app/internal/storage"
)

type JSONCategoryRepository struct {
	store *storage.JSONStore
}

func NewJSONCategoryRepository(store *storage.JSONStore) *JSONCategoryRepository {
	return &JSONCategoryRepository{store: store}
}

func (r *JSONCategoryRepository) Create(category models.Category) error {
	return r.store.UpdateWith(func(raw []byte) ([]byte, error) {
		var items []models.Category
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, err
		}

		for _, item := range items {
			if strings.EqualFold(item.Slug, category.Slug) {
				return nil, ErrSlugExists
			}
		}

		items = append(items, category)
		return json.Marshal(items)
	})
}

func (r *JSONCategoryRepository) Update(category models.Category) error {
	return r.store.UpdateWith(func(raw []byte) ([]byte, error) {
		var items []models.Category
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, err
		}

		found := false
		for i := range items {
			if items[i].ID == category.ID {
				found = true
				continue
			}
			if strings.EqualFold(items[i].Slug, category.Slug) {
				return nil, ErrSlugExists
			}
		}

		if !found {
			return nil, ErrNotFound
		}

		for i := range items {
			if items[i].ID == category.ID {
				items[i] = category
				break
			}
		}
		return json.Marshal(items)
	})
}

func (r *JSONCategoryRepository) Delete(id string) error {
	return r.store.UpdateWith(func(raw []byte) ([]byte, error) {
		var items []models.Category
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, err
		}

		next := make([]models.Category, 0, len(items))
		found := false
		for _, item := range items {
			if item.ID == id {
				found = true
				continue
			}
			next = append(next, item)
		}

		if !found {
			return nil, ErrNotFound
		}
		return json.Marshal(next)
	})
}

func (r *JSONCategoryRepository) FindByID(id string) (*models.Category, error) {
	var items []models.Category
	if err := r.store.ReadInto(&items); err != nil {
		return nil, err
	}

	for i := range items {
		if items[i].ID == id {
			c := items[i]
			return &c, nil
		}
	}
	return nil, ErrNotFound
}

func (r *JSONCategoryRepository) FindBySlug(slug string) (*models.Category, error) {
	var items []models.Category
	if err := r.store.ReadInto(&items); err != nil {
		return nil, err
	}

	for i := range items {
		if strings.EqualFold(items[i].Slug, slug) {
			c := items[i]
			return &c, nil
		}
	}
	return nil, ErrNotFound
}

func (r *JSONCategoryRepository) List() ([]models.Category, error) {
	var items []models.Category
	if err := r.store.ReadInto(&items); err != nil {
		return nil, err
	}
	return items, nil
}
