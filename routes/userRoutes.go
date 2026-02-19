package routes

import (
	"go-lang/handlers"
	"log"

	"github.com/gofiber/fiber/v2"
)

func UserRoutes(app *fiber.App) {

	users := app.Group("/users")

	users.Use(func(c *fiber.Ctx) error {
		log.Println("Users route")
		return c.Next()
	})

	users.Get("/", handlers.GetUsers)
	users.Get("/:id", handlers.GetUserID)
	users.Patch("/:id", handlers.UpdateUser)
	users.Post("/", handlers.CreateUser)
	users.Delete("/:id", handlers.DeleteUser)
	users.Put("/:id", handlers.ReplaceUser)
	users.Get("/:id/posts", handlers.GetPostsByUser)
}
