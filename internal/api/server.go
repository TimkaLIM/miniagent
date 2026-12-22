package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, err := fmt.Fprintln(w, `{"status":"correct"}`)
	if err != nil {
		log.Println("health error: ", err)
	}

}

func ServerStart() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	//OPEN SERVER
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	//in goroutine, for shutdown
	go func() {
		fmt.Println("Server is open on :8080")
		err := srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()
	//wait signal Ctrl+C
	quit := make(chan os.Signal, 1) //channel for OS signals
	signal.Notify(quit, os.Interrupt)
	<-quit //program is waiting Ctrl+C here.

	log.Println("Server is closing")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil { //принудительное заверешние сервера, запрещает новые сообщения
		log.Fatal("Forced termination: ", err) //+ ждет контекст 5 секунд
	}
	log.Println("Server is closed")
}
