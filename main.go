package main

import (
	"fiber-rest/dal"
	"fiber-rest/database"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New()

func main() {

	database.Connect()
	database.DB.AutoMigrate(&dal.Todo{})

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World")
	})

	type TodoCreate struct {
		Title string `validate:"required"`
	}

	app.Post("/todos", func(c *fiber.Ctx) error {
		t := new(TodoCreate)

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

		if res := database.DB.Create(&newTodo); res.Error != nil {
			return c.Status(500).JSON(fiber.Map{
				"message": "Failed to create todo",
			})
		}

		return c.JSON(fiber.Map{
			"message": "Todo Created Succesfully!",
		})

	})

	app.Listen("localhost:3000")

}
