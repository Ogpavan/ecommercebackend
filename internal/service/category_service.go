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

type CategoryService struct {
	categoryRepo repository.CategoryRepository
	productRepo  repository.ProductRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository, productRepo repository.ProductRepository) *CategoryService {
	return &CategoryService{
		categoryRepo: categoryRepo,
		productRepo:  productRepo,
	}
}

func (s *CategoryService) Create(name string, parentID *string) (*models.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrNameRequired
	}

	parentID, err := s.normalizeParent(parentID)
	if err != nil {
		return nil, err
	}

	slug, err := s.uniqueSlug(name, "")
	if err != nil {
		return nil, err
	}

	category := models.Category{
		ID:        uuid.NewString(),
		Name:      name,
		Slug:      slug,
		ParentID:  parentID,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.categoryRepo.Create(category); err != nil {
		return nil, err
	}
	return &category, nil
}

func (s *CategoryService) Update(id, name string, parentID *string) (*models.Category, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrNameRequired
	}

	parentID, err = s.normalizeParent(parentID)
	if err != nil {
		return nil, err
	}

	if parentID != nil && *parentID == id {
		return nil, ErrInvalidParentCategory
	}

	slug, err := s.uniqueSlug(name, id)
	if err != nil {
		return nil, err
	}

	category.Name = name
	category.Slug = slug
	category.ParentID = parentID

	if err := s.categoryRepo.Update(*category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) Delete(id string) error {
	products, err := s.productRepo.List()
	if err != nil {
		return err
	}
	for _, product := range products {
		if product.CategoryID == id {
			return ErrCategoryHasProducts
		}
	}
	return s.categoryRepo.Delete(id)
}

func (s *CategoryService) List() ([]models.Category, error) {
	return s.categoryRepo.List()
}

func (s *CategoryService) FindBySlug(slug string) (*models.Category, error) {
	return s.categoryRepo.FindBySlug(slug)
}

func (s *CategoryService) normalizeParent(parentID *string) (*string, error) {
	if parentID == nil {
		return nil, nil
	}
	p := strings.TrimSpace(*parentID)
	if p == "" {
		return nil, nil
	}
	_, err := s.categoryRepo.FindByID(p)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidParentCategory
		}
		return nil, err
	}
	return &p, nil
}

func (s *CategoryService) uniqueSlug(name, excludeID string) (string, error) {
	base := utils.Slugify(name)
	slug := base
	seq := 2
	for {
		found, err := s.categoryRepo.FindBySlug(slug)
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
