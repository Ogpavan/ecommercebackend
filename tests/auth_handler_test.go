package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"app/internal/handler"
	"app/internal/repository"
	"app/internal/routes"
	"app/internal/service"
	"app/internal/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func setupTestApp(t *testing.T) *fiber.App {
	t.Helper()

	store, err := storage.NewJSONStore(filepath.Join(t.TempDir(), "users.json"))
	require.NoError(t, err)

	userRepo := repository.NewJSONUserRepository(store)
	categoryStore, err := storage.NewJSONStore(filepath.Join(t.TempDir(), "categories.json"))
	require.NoError(t, err)
	productStore, err := storage.NewJSONStore(filepath.Join(t.TempDir(), "products.json"))
	require.NoError(t, err)

	categoryRepo := repository.NewJSONCategoryRepository(categoryStore)
	productRepo := repository.NewJSONProductRepository(productStore)
	authService := service.NewAuthService(userRepo, "test-secret")
	userService := service.NewUserService(userRepo)
	categoryService := service.NewCategoryService(categoryRepo, productRepo)
	productService := service.NewProductService(productRepo, categoryRepo)
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	catalogHandler := handler.NewCatalogHandler(categoryService, productService)

	app := fiber.New()
	routes.RegisterRoutes(app, authHandler, userHandler, catalogHandler, "test-secret")
	return app
}

func TestRegister(t *testing.T) {
	app := setupTestApp(t)

	body := map[string]string{
		"name":     "Alice",
		"email":    "alice@example.com",
		"password": "secret123",
	}
	raw, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, res.StatusCode)

	var payload map[string]any
	err = json.NewDecoder(res.Body).Decode(&payload)
	require.NoError(t, err)

	user := payload["user"].(map[string]any)
	require.Equal(t, "alice@example.com", user["email"])
	require.Equal(t, "admin", user["role"])
}

func TestLogin(t *testing.T) {
	app := setupTestApp(t)

	registerBody := map[string]string{
		"name":     "Bob",
		"email":    "bob@example.com",
		"password": "secret123",
	}
	registerRaw, err := json.Marshal(registerBody)
	require.NoError(t, err)

	registerReq := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(registerRaw))
	registerReq.Header.Set("Content-Type", "application/json")
	registerRes, err := app.Test(registerReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, registerRes.StatusCode)

	loginBody := map[string]string{
		"email":    "bob@example.com",
		"password": "secret123",
	}
	loginRaw, err := json.Marshal(loginBody)
	require.NoError(t, err)

	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(loginRaw))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRes, err := app.Test(loginReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, loginRes.StatusCode)

	var payload map[string]any
	err = json.NewDecoder(loginRes.Body).Decode(&payload)
	require.NoError(t, err)

	token := payload["token"].(string)
	require.NotEmpty(t, token)
}
