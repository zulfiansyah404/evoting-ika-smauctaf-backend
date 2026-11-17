package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"evoting-ika-smauctaf-backend/internal/config"
	"evoting-ika-smauctaf-backend/internal/database"
	"evoting-ika-smauctaf-backend/internal/services"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	// 0. Validasi keamanan konfigurasi rahasia worker (Fail-Fast)
	if err := config.ValidateWorkerSecrets(); err != nil {
		log.Fatalf("[FATAL KEAMANAN] Konfigurasi worker tidak aman: %v. Harap perbarui file .env dengan BALLOT_SECRET minimal 32 karakter", err)
	}

	db := database.InitDB()
	rdb := database.InitRedis()
	ballotService := services.NewBallotService(db, rdb)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Println("Ballot & feedback worker berjalan dan menunggu antrean Redis...")

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		if err := ballotService.RunWorker(ctx); err != nil && err != context.Canceled {
			fmt.Printf("ballot worker berhenti: %v\n", err)
		}
	}()

	go func() {
		defer wg.Done()
		if err := ballotService.RunFeedbackWorker(ctx); err != nil && err != context.Canceled {
			fmt.Printf("feedback worker berhenti: %v\n", err)
		}
	}()

	wg.Wait()
}
