package main

import (
	"fiber-rest/dal"
	"fiber-rest/database"
	"fiber-rest/services"

	"github.com/gofiber/fiber/v2"
)

func main() {

	database.Connect()
	database.DB.AutoMigrate(&dal.Todo{})

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World")
	})

	app.Post("/todos", services.CreateTodo)
	app.Get("/todos", services.GetTodos)
	app.Get("/todos/:todoID", services.GetTodo)
	app.Put("/todos/:todoID", services.UpdateTodo)
	app.Delete("/todos/:todoID", services.DeleteTodo)

	app.Listen("localhost:3000")

}
