package routes

import (
	"app/internal/handler"
	"app/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, authHandler *handler.AuthHandler, userHandler *handler.UserHandler, catalogHandler *handler.CatalogHandler, jwtSecret string) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	auth := app.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)

	users := app.Group("/users", middleware.JWTProtected(jwtSecret), middleware.AttachUserContext())
	users.Get("/me", userHandler.GetMe)
	users.Get("/", middleware.AdminOnly(), userHandler.ListUsers)

	catalog := app.Group("/catalog")
	catalog.Get("/categories", catalogHandler.ListCategories)
	catalog.Get("/categories/:slug/products", catalogHandler.ListProductsByCategorySlug)
	catalog.Get("/products/:slug", catalogHandler.GetProductBySlug)
	catalog.Get("/products", catalogHandler.SearchProducts)

	admin := app.Group("/admin", middleware.JWTProtected(jwtSecret), middleware.AttachUserContext(), middleware.AdminOnly())
	admin.Post("/categories", catalogHandler.CreateCategory)
	admin.Put("/categories/:id", catalogHandler.UpdateCategory)
	admin.Delete("/categories/:id", catalogHandler.DeleteCategory)
	admin.Post("/products", catalogHandler.CreateProduct)
	admin.Put("/products/:id", catalogHandler.UpdateProduct)
	admin.Delete("/products/:id", catalogHandler.DeleteProduct)
}
