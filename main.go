package main

import (
	"hush_saklar/config"
	"hush_saklar/control"
)

func main() {
	config, err := config.NewConfig("config.yaml")
	if err != nil {
		panic(err)
	}

	control.NewController(config)
}
