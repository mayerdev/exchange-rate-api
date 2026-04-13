package handler

import (
	"exchange-rate-api/internal/rates"
	"strings"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *rates.Service
}

func NewHandler(service *rates.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetRate(c fiber.Ctx) error {
	base := strings.ToUpper(c.Params("base"))
	quote := strings.ToUpper(c.Params("quote"))

	rate, err := h.service.GetRate(base, quote)
	if err != nil {
		msg := err.Error()
		if strings.HasPrefix(msg, "unsupported currency code") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": msg})
		}

		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": msg})
	}

	return c.JSON(fiber.Map{
		"base":  base,
		"quote": quote,
		"rate":  rate,
	})
}
