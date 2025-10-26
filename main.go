package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/visitha2001/go-mongo-crud/database"
	"github.com/visitha2001/go-mongo-crud/handlers"
	"github.com/visitha2001/go-mongo-crud/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file:", err)
	}
	app := fiber.New()
	// logger middleware
	app.Use(logger.New())

	// database connection
	database.Connect()
	handlers.InitBookHandlers()

	// cors middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000",
		AllowCredentials: true,
	}))

	// root route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	// register routes
	routes.BookRoutes(app)

	port := ":" + os.Getenv("PORT")
	if port == ":" {
		port = ":8082"
	}
	log.Println("Server running on port", port)
	if err := app.Listen(port); err != nil {
		log.Fatal(err)
	}
}
