package main

import (
	"log"

	"github.com/go-toast/toast"
)

func sendNotification(message string) {

	notification := toast.Notification{
		AppID:   "DRG Sync", // Reemplaza con un ID de tu aplicación o un ID genérico
		Title:   "Update de sincronizacion",
		Message: message,
		//Icon:   WIP
	}

	if err := notification.Push(); err != nil {
		log.Println(err.Error())
	}

}
