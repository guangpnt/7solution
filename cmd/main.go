package main

import (
	"7solution/internal/controller/route"
	"7solution/internal/core/service/util"
	db "7solution/internal/database"
	"7solution/lottery"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	fmt.Println("===== Initializing config =====")
	util.SetJWTSecret("SECRET")
	log.Println("JWT secret set successfully")

	fmt.Println("===== Initializing database... =====")
	database := db.NewDB()
	if err := database.Init(ctx); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer database.Close(ctx)

	fmt.Println("===== Initializing lottery... =====")
	lottery.InitDataset()

	handler := route.Setup()
	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer log.Println("HTTP server stopped")

		fmt.Println("===== Initializing rest api... =====")
		log.Printf("Server listening on %s\n", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}

	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				time.Sleep(3 * time.Second)
				log.Println("User count ticker stopped")
				return
			case <-ticker.C:
				util.CountUsers(ctx)
			}
		}
	}()

	<-sig
	cancel()

	log.Println("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	time.Sleep(3 * time.Second) // Simulate cleanup delay
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}

	wg.Wait()
}
