package tests

import (
	"fmt"
	"path/filepath"
	"testing"

	"app/internal/repository"
	"app/internal/service"
	"app/internal/storage"

	"github.com/stretchr/testify/require"
)

func setupCatalogServices(t *testing.T) (*service.CategoryService, *service.ProductService) {
	t.Helper()

	categoryStore, err := storage.NewJSONStore(filepath.Join(t.TempDir(), "categories.json"))
	require.NoError(t, err)
	productStore, err := storage.NewJSONStore(filepath.Join(t.TempDir(), "products.json"))
	require.NoError(t, err)

	categoryRepo := repository.NewJSONCategoryRepository(categoryStore)
	productRepo := repository.NewJSONProductRepository(productStore)

	categoryService := service.NewCategoryService(categoryRepo, productRepo)
	productService := service.NewProductService(productRepo, categoryRepo)
	return categoryService, productService
}

func TestCategoryCreation(t *testing.T) {
	categoryService, _ := setupCatalogServices(t)

	category, err := categoryService.Create("Electronics", nil)
	require.NoError(t, err)
	require.Equal(t, "electronics", category.Slug)
}

func TestProductCreation(t *testing.T) {
	categoryService, productService := setupCatalogServices(t)

	category, err := categoryService.Create("Books", nil)
	require.NoError(t, err)

	product, err := productService.Create("Go Book", "Learning Go", 19.99, 8, category.ID, []string{"img1"})
	require.NoError(t, err)
	require.Equal(t, "go-book", product.Slug)
	require.True(t, product.IsActive)
}

func TestSearchPagination(t *testing.T) {
	categoryService, productService := setupCatalogServices(t)
	category, err := categoryService.Create("Tech", nil)
	require.NoError(t, err)

	for i := 0; i < 15; i++ {
		_, err := productService.Create(fmt.Sprintf("Phone Model %d", i+1), "desc", float64(100+i), 5, category.ID, nil)
		require.NoError(t, err)
	}

	items, total, err := productService.Search("phone", 2, 10)
	require.NoError(t, err)
	require.Equal(t, 15, total)
	require.Len(t, items, 5)
}

func TestCategoryDeleteProtection(t *testing.T) {
	categoryService, productService := setupCatalogServices(t)
	category, err := categoryService.Create("Fashion", nil)
	require.NoError(t, err)

	_, err = productService.Create("T Shirt", "cotton", 10, 3, category.ID, nil)
	require.NoError(t, err)

	err = categoryService.Delete(category.ID)
	require.ErrorIs(t, err, service.ErrCategoryHasProducts)
}
