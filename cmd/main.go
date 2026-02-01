package main

import (
	assetmanager "github.com/AdamElHassanLeb/popos-gpu-switcher/assetmanager"
	services "github.com/AdamElHassanLeb/popos-gpu-switcher/internal/services"
)


func main() {
	var err error
	msgs, err := assetmanager.LoadMessages()
	if err != nil {
		panic(err)
	}

	service, err := services.GetGPUService()

	if err != nil {
		StartUI(service, false, msgs)
	} else {
		StartUI(service, true, msgs)
	}
}
