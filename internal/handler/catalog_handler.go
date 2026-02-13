package handler

import (
	"errors"
	"strconv"

	"app/internal/repository"
	"app/internal/service"

	"github.com/gofiber/fiber/v2"
)

type CatalogHandler struct {
	categoryService *service.CategoryService
	productService  *service.ProductService
}

func NewCatalogHandler(categoryService *service.CategoryService, productService *service.ProductService) *CatalogHandler {
	return &CatalogHandler{
		categoryService: categoryService,
		productService:  productService,
	}
}

func (h *CatalogHandler) ListCategories(c *fiber.Ctx) error {
	items, err := h.categoryService.List()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list categories"})
	}
	return c.JSON(fiber.Map{"categories": items})
}

func (h *CatalogHandler) ListProductsByCategorySlug(c *fiber.Ctx) error {
	category, err := h.categoryService.FindBySlug(c.Params("slug"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "category not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch category"})
	}

	products, err := h.productService.ListByCategory(category.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list products"})
	}
	return c.JSON(fiber.Map{"products": products})
}

func (h *CatalogHandler) GetProductBySlug(c *fiber.Ctx) error {
	product, err := h.productService.FindBySlug(c.Params("slug"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "product not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch product"})
	}
	if !product.IsActive {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "product not found"})
	}
	return c.JSON(fiber.Map{"product": product})
}

func (h *CatalogHandler) SearchProducts(c *fiber.Ctx) error {
	search := c.Query("search")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	products, total, err := h.productService.Search(search, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to search products"})
	}
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	return c.JSON(fiber.Map{
		"data":  products,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

func (h *CatalogHandler) CreateCategory(c *fiber.Ctx) error {
	var req struct {
		Name     string  `json:"name"`
		ParentID *string `json:"parent_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	item, err := h.categoryService.Create(req.Name, req.ParentID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNameRequired), errors.Is(err, service.ErrInvalidParentCategory):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create category"})
		}
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"category": item})
}

func (h *CatalogHandler) UpdateCategory(c *fiber.Ctx) error {
	var req struct {
		Name     string  `json:"name"`
		ParentID *string `json:"parent_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	item, err := h.categoryService.Update(c.Params("id"), req.Name, req.ParentID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNameRequired), errors.Is(err, service.ErrInvalidParentCategory):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		case errors.Is(err, service.ErrCategoryNotFound), errors.Is(err, repository.ErrNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "category not found"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update category"})
		}
	}
	return c.JSON(fiber.Map{"category": item})
}

func (h *CatalogHandler) DeleteCategory(c *fiber.Ctx) error {
	err := h.categoryService.Delete(c.Params("id"))
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCategoryHasProducts):
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		case errors.Is(err, repository.ErrNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "category not found"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete category"})
		}
	}
	return c.JSON(fiber.Map{"message": "category deleted"})
}

func (h *CatalogHandler) CreateProduct(c *fiber.Ctx) error {
	var req struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Price       float64  `json:"price"`
		Stock       int      `json:"stock"`
		CategoryID  string   `json:"category_id"`
		Images      []string `json:"images"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	item, err := h.productService.Create(req.Name, req.Description, req.Price, req.Stock, req.CategoryID, req.Images)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNameRequired), errors.Is(err, service.ErrPriceMustBePositive),
			errors.Is(err, service.ErrStockCannotBeNegative), errors.Is(err, service.ErrCategoryNotFound):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create product"})
		}
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"product": item})
}

func (h *CatalogHandler) UpdateProduct(c *fiber.Ctx) error {
	var req struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Price       float64  `json:"price"`
		Stock       int      `json:"stock"`
		CategoryID  string   `json:"category_id"`
		Images      []string `json:"images"`
		IsActive    bool     `json:"is_active"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	item, err := h.productService.Update(c.Params("id"), req.Name, req.Description, req.Price, req.Stock, req.CategoryID, req.Images, req.IsActive)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNameRequired), errors.Is(err, service.ErrPriceMustBePositive),
			errors.Is(err, service.ErrStockCannotBeNegative), errors.Is(err, service.ErrCategoryNotFound):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		case errors.Is(err, repository.ErrNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "product not found"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update product"})
		}
	}
	return c.JSON(fiber.Map{"product": item})
}

func (h *CatalogHandler) DeleteProduct(c *fiber.Ctx) error {
	err := h.productService.Delete(c.Params("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "product not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to disable product"})
	}
	return c.JSON(fiber.Map{"message": "product disabled"})
}
