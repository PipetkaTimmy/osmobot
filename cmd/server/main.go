package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"osmobot/internal/config"
	"osmobot/internal/httpapi"
	"osmobot/internal/telegram"
)

func main() {
	cfg, err := config.Load(".env")
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	tgClient := telegram.NewClient(cfg.TGBotToken, 7*time.Second)
	handler, err := httpapi.NewContactHandler(httpapi.ContactHandlerConfig{
		Sender:       tgClient,
		ChatID:       cfg.TGChatID,
		ThreadID:     cfg.TGThreadID,
		CORSOrigin:   cfg.CORSOrigin,
		SendTimeout:  7 * time.Second,
	})
	if err != nil {
		log.Fatalf("handler error: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/contact", handler)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-shutdownCtx.Done()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	fmt.Println("server stopped")
}
