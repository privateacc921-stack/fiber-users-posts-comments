package routes

import (
	"go-lang/handlers"
	"log"

	"github.com/gofiber/fiber/v2"
)

func PostRoutes(app *fiber.App) {

	posts := app.Group("/posts")

	posts.Use(func(c *fiber.Ctx) error {
		log.Println("Posts route")
		return c.Next()
	})

	posts.Get("/", handlers.GetPosts)
	posts.Get("/:id", handlers.GetPostID)
	posts.Post("/", handlers.CreatePost)
	posts.Delete("/:id", handlers.DeletePost)
	posts.Put("/:id", handlers.ReplacePost)
	posts.Patch("/:id", handlers.UpdatePost)
	posts.Get("/:id/comments", handlers.GetCommentByPost)
}
