package repository

import "app/internal/models"

type CategoryRepository interface {
	Create(category models.Category) error
	Update(category models.Category) error
	Delete(id string) error
	FindByID(id string) (*models.Category, error)
	FindBySlug(slug string) (*models.Category, error)
	List() ([]models.Category, error)
}
