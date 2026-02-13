package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"app/internal/models"
	"app/internal/repository"
	"app/pkg/utils"

	"github.com/google/uuid"
)

type ProductService struct {
	productRepo  repository.ProductRepository
	categoryRepo repository.CategoryRepository
}

func NewProductService(productRepo repository.ProductRepository, categoryRepo repository.CategoryRepository) *ProductService {
	return &ProductService{
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *ProductService) Create(name, description string, price float64, stock int, categoryID string, images []string) (*models.Product, error) {
	name = strings.TrimSpace(name)
	categoryID = strings.TrimSpace(categoryID)
	if name == "" {
		return nil, ErrNameRequired
	}
	if price <= 0 {
		return nil, ErrPriceMustBePositive
	}
	if stock < 0 {
		return nil, ErrStockCannotBeNegative
	}
	if _, err := s.categoryRepo.FindByID(categoryID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	slug, err := s.uniqueSlug(name, "")
	if err != nil {
		return nil, err
	}

	product := models.Product{
		ID:          uuid.NewString(),
		Name:        name,
		Slug:        slug,
		Description: strings.TrimSpace(description),
		Price:       price,
		Stock:       stock,
		CategoryID:  categoryID,
		Images:      images,
		IsActive:    true,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}
	return &product, nil
}

func (s *ProductService) Update(id, name, description string, price float64, stock int, categoryID string, images []string, isActive bool) (*models.Product, error) {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	name = strings.TrimSpace(name)
	categoryID = strings.TrimSpace(categoryID)
	if name == "" {
		return nil, ErrNameRequired
	}
	if price <= 0 {
		return nil, ErrPriceMustBePositive
	}
	if stock < 0 {
		return nil, ErrStockCannotBeNegative
	}
	if _, err := s.categoryRepo.FindByID(categoryID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	slug, err := s.uniqueSlug(name, id)
	if err != nil {
		return nil, err
	}

	product.Name = name
	product.Slug = slug
	product.Description = strings.TrimSpace(description)
	product.Price = price
	product.Stock = stock
	product.CategoryID = categoryID
	product.Images = images
	product.IsActive = isActive

	if err := s.productRepo.Update(*product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) Delete(id string) error {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return err
	}
	if !product.IsActive {
		return nil
	}
	product.IsActive = false
	return s.productRepo.Update(*product)
}

func (s *ProductService) FindBySlug(slug string) (*models.Product, error) {
	return s.productRepo.FindBySlug(slug)
}

func (s *ProductService) ListByCategory(categoryID string) ([]models.Product, error) {
	all, err := s.productRepo.ListByCategory(categoryID)
	if err != nil {
		return nil, err
	}
	active := make([]models.Product, 0, len(all))
	for _, product := range all {
		if product.IsActive {
			active = append(active, product)
		}
	}
	return active, nil
}

func (s *ProductService) Search(query string, page, limit int) ([]models.Product, int, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	return s.productRepo.SearchByName(query, page, limit)
}

func (s *ProductService) uniqueSlug(name, excludeID string) (string, error) {
	base := utils.Slugify(name)
	slug := base
	seq := 2
	for {
		found, err := s.productRepo.FindBySlug(slug)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return slug, nil
			}
			return "", err
		}
		if excludeID != "" && found.ID == excludeID {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, seq)
		seq++
	}
}
