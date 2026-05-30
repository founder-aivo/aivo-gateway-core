package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func DefaultStack() []fiber.Handler {
	return []fiber.Handler{
		recover.New(),
		cors.New(cors.Config{
			AllowOrigins: "https://aivo.sh,https://swap.aivo.sh,https://app.aivo.sh",
			AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
			AllowHeaders: "Origin, Content-Type, Accept, X-Aivo-API-Key, X-Aivo-Org-ID, Authorization, X-Request-ID",
		}),
	}
}
