package api

import (
	"github.com/ABA-Developer/go-logger"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

var logApi = logger.NewSync("API", false)

type API struct {
	app             *fiber.App
	onStateHandler  func(state bool)
	onStatusHandler func() bool
}

func NewAPI() *API {
	api := new(API)
	api.app = fiber.New(fiber.Config{DisableStartupMessage: true})
	api.app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))
	api.app.Post("/api/v1/state", api.stateHandler)
	api.app.Get("/api/v1/status", api.statusHandler)
	return api
}

func (api *API) Listen(address string) {
	logApi.Infof("Starting server on %s", address)
	if err := api.app.Listen(address); err != nil {
		logApi.Errorf("failed to start server: %v", err)
	}
}

func (api *API) OnState(onStateHandler func(state bool)) {
	api.onStateHandler = onStateHandler
}

func (api *API) OnStatus(onStatusHandler func() bool) {
	api.onStatusHandler = onStatusHandler
}

func (api *API) stateHandler(ctx *fiber.Ctx) error {
	type Request struct {
		State bool `json:"state"`
	}

	var req Request
	if err := ctx.BodyParser(&req); err != nil {
		logApi.Errorf("error parse state request %v", err)
		return ctx.JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	logApi.Infof("state request: %v", req.State)

	if api.onStateHandler == nil {
		logApi.Errorf("onStateHandler is not set")
		return ctx.JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	api.onStateHandler(req.State)

	return ctx.JSON(fiber.Map{
		"status": "ok",
	})
}

func (api *API) statusHandler(ctx *fiber.Ctx) error {
	if api.onStatusHandler == nil {
		logApi.Errorf("onStatusHandler is not set")
		return ctx.JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	status := api.onStatusHandler()
	return ctx.JSON(fiber.Map{
		"status": status,
	})
}
