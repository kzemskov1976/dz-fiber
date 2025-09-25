package main

import (
	"fiber/dz/config"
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

	fmt.Println(conf)

	app := fiber.New()
	app.Use(slogfiber.New(customLogger))
	app.Use(recover.New())

	pages.NewHandler(app)
	app.Listen(fmt.Sprintf(":%d", conf.Port))

}
