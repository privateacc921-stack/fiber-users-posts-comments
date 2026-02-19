package handlers

import (
	"go-lang/models"
	"go-lang/responses"
	"go-lang/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetUsers(c *fiber.Ctx) error {
	users, err := services.GetUsers()
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > len(users) {
		limit = len(users)
	}

	return responses.Success(c, users)
}

func GetUserID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	user, err := services.GetUserID(id)
	if err != nil {
		return responses.Error(c, 404, "user not found")
	}

	return responses.Success(c, user)
}

func CreateUser(c *fiber.Ctx) error {
	var user models.User
	if err := c.BodyParser(&user); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createdUser, err := services.CreateUser(user)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}
	return responses.Success(c, createdUser)
}

func DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}
	err = services.DeleteUser(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.SendStatus(204)
}

func ReplaceUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var updated models.User
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	user, err := services.ReplaceUser(id, updated)
	if err != nil {
		return responses.Error(c, 404, "error")
	}
	return responses.Success(c, user)

}

func UpdateUser(c *fiber.Ctx) error {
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

	user, err := services.UpdateUser(id, data)
	if err != nil {
		return responses.Error(c, 404, "user not found")
	}

	return responses.Success(c, user)
}
