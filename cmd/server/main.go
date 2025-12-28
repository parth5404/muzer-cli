package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/parth5404/muzer-cli/internal/db"
	"github.com/parth5404/muzer-cli/internal/handler"
)

func main() {
	// Load env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// Root context (app lifetime)
	rootCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// DB connect
	client, err := db.ConnectDB(rootCtx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(rootCtx)

	// Gin setup
	router := gin.Default()

	checkHandler := handler.NewCheckerHandler(client)
	router.POST("/ping", checkHandler.Checker)

	log.Println("Server running on :8080")
	router.Run(":8081")
}
