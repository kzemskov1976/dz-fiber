package main

import (
	"fiber/dz/config"
	"fiber/dz/internal/api"
	"fiber/dz/internal/pages"
	"fiber/dz/pkg/logger"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	slogfiber "github.com/samber/slog-fiber"
)

func main() {
	config.Init()
	conf := config.NewConfig()
	logConfig := config.NewLoggerConfig()
	customLogger := logger.NewLogger(logConfig)
	// engine := html.New("./html", ".html")

	fmt.Println(conf)

	app := fiber.New(fiber.Config{
		// Views: engine,
	})
	app.Use(slogfiber.New(customLogger))
	app.Static("/public", "./public")
	app.Use(recover.New())

	pages.NewHandler(app)
	api.NewHandler(app)
	app.Listen(fmt.Sprintf(":%d", conf.Port))
}
