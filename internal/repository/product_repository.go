package repository

import "app/internal/models"

type ProductRepository interface {
	Create(product models.Product) error
	Update(product models.Product) error
	Delete(id string) error
	FindByID(id string) (*models.Product, error)
	FindBySlug(slug string) (*models.Product, error)
	List() ([]models.Product, error)
	ListByCategory(categoryID string) ([]models.Product, error)
	SearchByName(query string, page, limit int) ([]models.Product, int, error)
}
