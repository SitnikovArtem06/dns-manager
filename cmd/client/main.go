package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/SitnikovArtem06/dns-manager/internal/cli"
	"github.com/spf13/pflag"
)

func main() {
	pflag.Usage = func() {
		_, _ = fmt.Fprintf(pflag.CommandLine.Output(), "DNS manager CLI\n\n")
		pflag.PrintDefaults()
	}

	action := pflag.String("action", "", "action: list, add, remove")
	server := pflag.String("server", "", "dns server ip")
	apiURL := pflag.String("api-url", "http://127.0.0.1:8080", "dns api base url")

	pflag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := cli.NewClient(*apiURL)

	switch *action {
	case "list":
		servers, err := client.List(ctx)
		if err != nil {
			log.Fatalf("list dns servers: %v", err)
		}

		for _, dnsServer := range servers {
			fmt.Println(dnsServer)
		}

	case "add":
		if *server == "" {
			log.Print("server is required for add action")
			pflag.Usage()
			os.Exit(2)
		}

		if err := client.Add(ctx, *server); err != nil {
			log.Fatalf("add dns server: %v", err)
		}

		log.Printf("dns server added: %s", *server)

	case "remove":
		if *server == "" {
			log.Print("server is required for remove action")
			pflag.Usage()
			os.Exit(2)
		}

		if err := client.Remove(ctx, *server); err != nil {
			log.Fatalf("remove dns server: %v", err)
		}

		log.Printf("dns server removed: %s", *server)

	default:
		log.Printf("unknown or empty action: %q", *action)
		pflag.Usage()
		os.Exit(2)
	}
}
