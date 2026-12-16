package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CreatorB/creatorbe.com/internal/site"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8899", "alamat listen")
	baseURL := flag.String("base-url", "https://creatorbe.com", "URL dasar untuk canonical, sitemap, dan feed")
	flag.Parse()

	handler := site.New(*baseURL)

	server := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          log.New(os.Stderr, "creatorbe.com ", log.LstdFlags),
	}

	stop := make(chan struct{})
	go func() {
		signalCh := make(chan os.Signal, 1)
		signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
		<-signalCh
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("gagal shut down rapi: %v", err)
		}
		close(stop)
	}()

	log.Printf("creatorbe.com listen pada %s (base-url %s)", *addr, *baseURL)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
	<-stop
}
