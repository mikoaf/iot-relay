package control

func setState(state bool) {
	gpioPin.SetState(state)
}

func getStatus() bool {
	return gpioPin.GetState()
}
