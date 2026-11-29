package main

import (
	"fiber-rest/dal"
	"fiber-rest/database"

	"github.com/gofiber/fiber/v2"
)

func main() {

	database.Connect()
	database.DB.AutoMigrate(&dal.Todo{})

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World")
	})

	type TodoCreate struct {
		Title string
	}

	app.Post("/todos", func(c *fiber.Ctx) error {
		t := new(TodoCreate)

		if err := c.BodyParser(t); err != nil {
			return err
		}

		newTodo := dal.Todo{
			Title: t.Title,
		}

		res := database.DB.Create(&newTodo)

		if res.Error != nil {
			return res.Error
		}

		return c.JSON(fiber.Map{
			"message": "Todo Created Succesfully!",
		})

	})

	app.Listen("localhost:3000")

}
