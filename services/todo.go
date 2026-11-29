package services

import (
	"fiber-rest/dal"
	"fiber-rest/types"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New()

func CreateTodo(c *fiber.Ctx) error {
	t := new(types.TodoCreateDTO)

	if err := c.BodyParser(t); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Bad Request",
		})
	}

	if err := validate.Struct(t); err != nil {

		valErr := err.(validator.ValidationErrors)[0]
		message := fmt.Sprintf("Field: '%s', failed on '%s' with your value: '%s'", valErr.Field(), valErr.Tag(), valErr.Value())

		return c.Status(400).JSON(fiber.Map{
			"message": message,
		})
	}

	newTodo := dal.Todo{
		Title: t.Title,
	}

	if res := dal.CreateTodo(&newTodo); res.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Failed to create todo",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Todo Created Succesfully!",
	})

}

func GetTodos(c *fiber.Ctx) error {
	todos := []types.TodoResponse{}

	res := dal.GetTodos(&todos)
	if res.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Failed to get todos",
		})
	}
	return c.JSON(todos)
}
