package middlewares

import (
	"doceaurora.local/app/messages"
	"github.com/gofiber/fiber/v2"
)

func Message() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		msgs := messages.LoadMessages(ctx)
		ctx.Locals("Messages", msgs)

		return ctx.Next()
	}
}
