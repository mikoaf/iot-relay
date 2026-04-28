package gpio

import (
	"hush_saklar/config"
	"os"

	"github.com/ABA-Developer/go-logger"
	"github.com/stianeikeland/go-rpio"
)

var logGpio = logger.NewSync("GPIO", false)

type Pinout struct {
	relay1 rpio.Pin
	relay2 rpio.Pin
	relay3 rpio.Pin
	relay4 rpio.Pin
}

type GpioHandler struct {
	pin Pinout
}

func NewGpioHandler(cfg config.Pinout) *GpioHandler {
	// Open and map memory to access gpio, check for errors
	logGpio.SetDefaultStyle()
	if err := rpio.Open(); err != nil {
		logGpio.Errorf("open error: %v", err)
		os.Exit(1)
	}

	gpio := new(GpioHandler)
	gpio.pin.relay1 = rpio.Pin(cfg.Relay1)
	gpio.pin.relay2 = rpio.Pin(cfg.Relay2)
	gpio.pin.relay3 = rpio.Pin(cfg.Relay3)
	gpio.pin.relay4 = rpio.Pin(cfg.Relay4)
	gpio.pin.relay1.PullUp()
	gpio.pin.relay1.Output()
	gpio.pin.relay2.Output()
	gpio.pin.relay3.Output()
	gpio.pin.relay4.Output()
	return gpio
}

func (gpio *GpioHandler) SetState(state bool) error {
	var target rpio.State
	if state {
		target = rpio.High
	} else {
		target = rpio.Low
	}

	gpio.pin.relay1.Write(target)
	logGpio.Infof("set state : %t", state)
	return nil
}

func (gpio *GpioHandler) GetState() bool {
	return gpio.pin.relay1.Read() == rpio.High
}
