package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"evoting-ika-smauctaf-backend/internal/database"
	"evoting-ika-smauctaf-backend/internal/services"
)

func main() {
	db := database.InitDB()
	rdb := database.InitRedis()
	ballotService := services.NewBallotService(db, rdb)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Println("Ballot worker berjalan dan menunggu antrean Redis...")
	if err := ballotService.RunWorker(ctx); err != nil && err != context.Canceled {
		fmt.Printf("ballot worker berhenti: %v\n", err)
	}
}
