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

	app.Listen("localhost:3000")

}
