package control

import (
	"hush_saklar/api"
	"hush_saklar/config"
	"hush_saklar/gpio"

	"github.com/ABA-Developer/go-logger"
)

var (
	apiClient *api.API
	gpioPin   *gpio.GpioHandler
	logCtrl   *logger.LoggerSync
)

func NewController(cfg *config.Config) {
	logCtrl = logger.NewSync("CONTROL", false)
	logCtrl.SetDebugStyle()

	gpioPin = gpio.NewGpioHandler(cfg.Pinout)
	apiClient = api.NewAPI()
	apiClient.OnState(setState)
	apiClient.OnStatus(getStatus)
	logCtrl.Infof("Server is starting on %s", cfg.BaseUrl)
	apiClient.Listen(cfg.BaseUrl)
}
