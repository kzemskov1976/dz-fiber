package pages

import (
	"fiber/dz/pkg/tadapter"
	"fiber/dz/views"

	"github.com/gofiber/fiber/v2"
)

type PagesHandler struct {
	router fiber.Router
}

type topmenu struct {
	Menu []string
}

func NewHandler(router fiber.Router) {
	h := &PagesHandler{
		router: router,
	}
	h.router.Get("/pages", h.home)
}

func (h *PagesHandler) home(c *fiber.Ctx) error {
	// mainMenu := &topmenu{
	// 	Menu: []string{
	// 		"Еда",
	// 		"Животные",
	// 		"Машины",
	// 		"Спорт",
	// 		"Музыка",
	// 		"Технологии",
	// 		"Прочее",
	// 	},
	// }
	// return c.SendString("Hello")
	// return c.Render("main", mainMenu)
	components := views.Main()
	return tadapter.Render(c, components)
}
