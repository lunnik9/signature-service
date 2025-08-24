package main

import (
	"fiskaly/signature-service/persistence"
	"fiskaly/signature-service/service"
	"log"

	"fiskaly/signature-service/api"
)

const (
	ListenAddress = ":8080"
)

func main() {
	deviceStorage := persistence.NewDeviceStorage()
	signatureStorage := persistence.NewSignatureStorage()

	locker := service.NewLocker()
	svc := service.NewSignatureService(locker, deviceStorage, signatureStorage)

	server := api.NewServer(ListenAddress, svc)

	log.Printf("starting server on %s\n", ListenAddress)

	if err := server.Run(); err != nil {
		log.Fatal("Could not start server on ", ListenAddress)
	}
}
