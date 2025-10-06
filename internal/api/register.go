package api

import (
	"fiber/dz/pkg/validator"

	"github.com/gobuffalo/validate"
	"github.com/gobuffalo/validate/validators"
	"github.com/gofiber/fiber/v2"
)

type ApiHandler struct {
	router fiber.Router
}

func NewHandler(router fiber.Router) {
	h := &ApiHandler{
		router: router,
	}
	h.router.Post("/api/register", h.register)
}

func (h *ApiHandler) register(c *fiber.Ctx) error {
	form := RegisterRequest{
		Email:    c.FormValue("email"),
		Name:     c.FormValue("name"),
		Password: c.FormValue("password"),
	}

	errors := validate.Validate(
		&validators.EmailIsPresent{Name: "Email", Field: form.Email, Message: "Email не задан или не верный"},
		&validators.StringIsPresent{Name: "Name", Field: form.Name, Message: "Имя не задано"},
		&validators.StringIsPresent{Name: "Password", Field: form.Password, Message: "Пароль не задан"},
	)
	switch len(errors.Errors) > 0 {
	case true:
		return c.SendString(validator.FormatError(errors))
	default:
		return c.SendString("Register success")
	}
}
