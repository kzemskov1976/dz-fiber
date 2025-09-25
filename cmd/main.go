package main

import (
	"fiber/dz/config"
	"fiber/dz/internal/pages"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	config.AppInit()
	conf := config.NewConfig()
	fmt.Println(conf)

	app := fiber.New()
	app.Use(recover.New())

	pages.NewHandler(app)
	app.Listen(":3000")

}
