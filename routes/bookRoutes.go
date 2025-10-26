package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/visitha2001/go-mongo-crud/handlers"
)

func BookRoutes(app *fiber.App) {
	route := app.Group("/api/books")
	route.Post("/", handlers.CreateBook)
	route.Get("/", handlers.GetBooks)
	route.Get("/:id", handlers.GetBook)
	route.Put("/:id", handlers.UpdateBook)
	route.Delete("/:id", handlers.DeleteBook)
}
