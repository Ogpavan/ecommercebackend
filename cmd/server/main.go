package main

import (
	"log"

	"app/internal/config"
	"app/internal/handler"
	"app/internal/repository"
	"app/internal/routes"
	"app/internal/service"
	"app/internal/storage"

	"github.com/gofiber/fiber/v2"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	userStore, err := storage.NewJSONStore("data/users.json")
	if err != nil {
		log.Fatalf("failed to initialize json store: %v", err)
	}
	categoryStore, err := storage.NewJSONStore("data/categories.json")
	if err != nil {
		log.Fatalf("failed to initialize categories store: %v", err)
	}
	productStore, err := storage.NewJSONStore("data/products.json")
	if err != nil {
		log.Fatalf("failed to initialize products store: %v", err)
	}

	userRepo := repository.NewJSONUserRepository(userStore)
	categoryRepo := repository.NewJSONCategoryRepository(categoryStore)
	productRepo := repository.NewJSONProductRepository(productStore)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	userService := service.NewUserService(userRepo)
	categoryService := service.NewCategoryService(categoryRepo, productRepo)
	productService := service.NewProductService(productRepo, categoryRepo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	catalogHandler := handler.NewCatalogHandler(categoryService, productService)

	app := fiber.New()
	routes.RegisterRoutes(app, authHandler, userHandler, catalogHandler, cfg.JWTSecret)

	log.Printf("server listening on :%s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
