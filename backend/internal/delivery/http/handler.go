package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kberktavli/crypto-aggregator/internal/service"
)

type CryptoHandler struct {
	svc *service.CryptoService
}

// NewCryptoHandler: Handler'ı oluşturur ve servisi içine alır
func NewCryptoHandler(svc *service.CryptoService) *CryptoHandler {
	return &CryptoHandler{svc: svc}
}

// RegisterRoutes: Rotaları tanımlıyoruz
func (h *CryptoHandler) RegisterRoutes(app *fiber.App) {
	// Örn: /api/prices adresine gelen get istegini getlatestprices fonksiyonuna yönlendir
	app.Get("/api/prices", h.GetLatestPrices)
}

// GetLatestPrices: Tarayıcıdan gelen isteği işler
func (h *CryptoHandler) GetLatestPrices(c *fiber.Ctx) error {
	data, err := h.svc.GetAllLatestPrices()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(data)
}
