package handlers

import (
	"go-lang/models"
	"go-lang/responses"
	"go-lang/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetPosts(c *fiber.Ctx) error {
	posts, err := services.GetPosts()
	if err != nil {
		return responses.Error(c, 500, "error")
	}

	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > len(posts) {
		limit = len(posts)
	}

	return responses.Success(c, posts)
}

func GetPostID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	post, err := services.GetPostID(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, post)

}

func GetPostsByUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	post, err := services.GetPostByUser(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, post)
}

func CreatePost(c *fiber.Ctx) error {
	var post models.Post
	if err := c.BodyParser(&post); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createdPost, err := services.CreatePost(post)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}
	return responses.Success(c, createdPost)
}

func DeletePost(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}
	if err := services.DeletePost(id); err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.SendStatus(204)
}

func ReplacePost(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var updated models.Post
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	post, err := services.ReplacePost(id, updated)
	if err != nil {
		return responses.Error(c, 404, "error")
	}
	return responses.Success(c, post)

}

func UpdatePost(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	if len(data) == 0 {
		return responses.Error(c, 400, "empty body")
	}

	post, err := services.UpdatePost(id, data)
	if err != nil {
		return responses.Error(c, 404, "post not found")
	}

	return responses.Success(c, post)
}
