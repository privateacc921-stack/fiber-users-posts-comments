package routes

import (
	"go-lang/handlers"
	"log"

	"github.com/gofiber/fiber/v2"
)

func CommentRoutes(app *fiber.App) {

	comms := app.Group("/comms")

	comms.Use(func(c *fiber.Ctx) error {
		log.Println("Comments route")
		return c.Next()
	})

	comms.Get("/", handlers.GetComments)
	comms.Get("/:id", handlers.GetCommentID)
	comms.Post("/", handlers.CreateComment)
	comms.Delete("/:id", handlers.DeleteComment)
	comms.Put("/:id", handlers.ReplaceComment)
	comms.Patch("/:id", handlers.UpdateComment)
}
