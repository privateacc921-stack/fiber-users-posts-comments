package handlers

import (
	"go-lang/models"
	"go-lang/responses"
	"go-lang/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetComments(c *fiber.Ctx) error {
	comms, err := services.GetComments()
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > len(comms) {
		limit = len(comms)
	}

	return responses.Success(c, comms)
}

func GetCommentID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	comm, err := services.GetCommentID(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, comm)

}

func GetCommentByPost(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	comm, err := services.GetCommentByPost(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, comm)
}

func CreateComment(c *fiber.Ctx) error {
	var comm models.Comments
	if err := c.BodyParser(&comm); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createdComm, err := services.CreateComment(comm)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}
	return responses.Success(c, createdComm)
}

func DeleteComment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}
	if err := services.DeleteComment(id); err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.SendStatus(204)
}

func ReplaceComment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var updated models.Comments
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	comm, err := services.ReplaceComment(id, updated)
	if err != nil {
		return responses.Error(c, 404, "error")
	}
	return responses.Success(c, comm)

}

func UpdateComment(c *fiber.Ctx) error {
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

	comm, err := services.UpdateComment(id, data)
	if err != nil {
		return responses.Error(c, 404, "comment not found")
	}

	return responses.Success(c, comm)
}
