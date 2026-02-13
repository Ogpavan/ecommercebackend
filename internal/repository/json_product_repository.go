package repository

import (
	"encoding/json"
	"strings"

	"app/internal/models"
	"app/internal/storage"
)

type JSONProductRepository struct {
	store *storage.JSONStore
}

func NewJSONProductRepository(store *storage.JSONStore) *JSONProductRepository {
	return &JSONProductRepository{store: store}
}

func (r *JSONProductRepository) Create(product models.Product) error {
	return r.store.UpdateWith(func(raw []byte) ([]byte, error) {
		var items []models.Product
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, err
		}

		for _, item := range items {
			if strings.EqualFold(item.Slug, product.Slug) {
				return nil, ErrSlugExists
			}
		}

		items = append(items, product)
		return json.Marshal(items)
	})
}

func (r *JSONProductRepository) Update(product models.Product) error {
	return r.store.UpdateWith(func(raw []byte) ([]byte, error) {
		var items []models.Product
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, err
		}

		found := false
		for i := range items {
			if items[i].ID == product.ID {
				found = true
				continue
			}
			if strings.EqualFold(items[i].Slug, product.Slug) {
				return nil, ErrSlugExists
			}
		}

		if !found {
			return nil, ErrNotFound
		}

		for i := range items {
			if items[i].ID == product.ID {
				items[i] = product
				break
			}
		}
		return json.Marshal(items)
	})
}

func (r *JSONProductRepository) Delete(id string) error {
	return r.store.UpdateWith(func(raw []byte) ([]byte, error) {
		var items []models.Product
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, err
		}

		found := false
		next := make([]models.Product, 0, len(items))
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

func (r *JSONProductRepository) FindByID(id string) (*models.Product, error) {
	var items []models.Product
	if err := r.store.ReadInto(&items); err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == id {
			p := items[i]
			return &p, nil
		}
	}
	return nil, ErrNotFound
}

func (r *JSONProductRepository) FindBySlug(slug string) (*models.Product, error) {
	var items []models.Product
	if err := r.store.ReadInto(&items); err != nil {
		return nil, err
	}
	for i := range items {
		if strings.EqualFold(items[i].Slug, slug) {
			p := items[i]
			return &p, nil
		}
	}
	return nil, ErrNotFound
}

func (r *JSONProductRepository) List() ([]models.Product, error) {
	var items []models.Product
	if err := r.store.ReadInto(&items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *JSONProductRepository) ListByCategory(categoryID string) ([]models.Product, error) {
	var items []models.Product
	if err := r.store.ReadInto(&items); err != nil {
		return nil, err
	}
	filtered := make([]models.Product, 0)
	for _, item := range items {
		if item.CategoryID == categoryID {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

func (r *JSONProductRepository) SearchByName(query string, page, limit int) ([]models.Product, int, error) {
	var items []models.Product
	if err := r.store.ReadInto(&items); err != nil {
		return nil, 0, err
	}

	query = strings.ToLower(strings.TrimSpace(query))
	filtered := make([]models.Product, 0)
	for _, item := range items {
		if !item.IsActive {
			continue
		}
		if query == "" || strings.Contains(strings.ToLower(item.Name), query) {
			filtered = append(filtered, item)
		}
	}

	total := len(filtered)
	start := (page - 1) * limit
	if start >= total {
		return []models.Product{}, total, nil
	}

	end := start + limit
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}
