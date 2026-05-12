package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SitnikovArtem06/dns-manager/internal/dns"
	"github.com/SitnikovArtem06/dns-manager/internal/httpapi"
	"github.com/spf13/pflag"
)

const (
	shutdownTimeout   = 5 * time.Second
	readHeaderTimeout = 3 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
)

func main() {
	port := pflag.String("port", "8080", "server port")
	resolvPath := pflag.String("resolv-conf", "/etc/resolv.conf", "path to resolv.conf file")
	pflag.Parse()

	logger := log.New(os.Stdout, "dns-server: ", log.LstdFlags)
	service := dns.NewService(*resolvPath)
	handler := httpapi.NewHandler(service, logger)

	server := &http.Server{
		Addr:              ":" + *port,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	serverErrCh := make(chan error, 1)
	go func() {
		logger.Printf("starting server on :%s", *port)
		serverErrCh <- server.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case err := <-serverErrCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("server failed: %v", err)
		}
		return
	case <-sigCh:
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Printf("graceful shutdown failed: %v", err)
	}

	logger.Print("server stopped")
}
