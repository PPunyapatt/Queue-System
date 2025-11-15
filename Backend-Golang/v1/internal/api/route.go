package api

import (
	"github.com/PPunyapatt/Queue-System/v1/internal/api/handler"
	"github.com/gofiber/fiber/v2"
)

func Route(
	app *fiber.App,
	api *handler.ApiHandler,
) {
	version := "/api/v1"

	queue := app.Group(version + "/queue")
	queue.Get("/", api.GetQueue)
	queue.Get("/increase", api.GetQueueIncr)
	queue.Delete("/reset", api.ClearQueue)
}
