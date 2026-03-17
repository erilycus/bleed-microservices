package main

import (
	"context"
	"log"
	"os"

	"bitbucket.org/assguard-securities/accounts_service"
)

var (
	listenAddr = "localhost:50051"
)

func main() {
	server := accounts_service.NewServer(context.Background())
	if err := server.Start(listenAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	defer server.Stop()
	select {}
}

func init() {
	os.Setenv("ENV", "development")
}
