package main

import (
	"bufio"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/polymr/polymr/internal/agents"
	"github.com/polymr/polymr/internal/notify"
	"github.com/polymr/polymr/internal/router"
	"github.com/polymr/polymr/internal/slack"
)

// loadDotEnv loads KEY=VALUE pairs from a .env file in the working directory
// into the process environment, without overwriting variables that are already
// set. Keeps the MVP dependency-free — no godotenv needed. Missing file is fine.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, val)
		}
	}
}

func main() {
	// Load .env into the process environment, then (re)initialize the packages
	// that read tokens. Their package init() ran before main() and saw an empty
	// environment, so we explicitly re-init after loading the file. This makes a
	// plain `.env` + `make run` work with no exported shell variables.
	loadDotEnv(".env")
	slack.Init()
	notify.Init()

	port := os.Getenv("PORT")
	if port == "" {
		port = "49710"
	}
	// Bind to loopback only — the router is reached locally by the Next.js
	// frontend (and tailscale serve in front of it). It must never be exposed
	// to the LAN or the internet directly.
	bind := os.Getenv("BIND_ADDR")
	if bind == "" {
		bind = "127.0.0.1"
	}

	manager := agents.NewManager()
	manager.SlackPost = slack.PostMessage
	manager.SlackPostTS = slack.PostMessageTS
	manager.SlackThreadReply = slack.PostThreadReply
	manager.SlackOwnerID = os.Getenv("SLACK_OWNER_ID")

	r := router.NewWithManager(manager)

	srv := &http.Server{
		Addr:    bind + ":" + port,
		Handler: r,
	}

	go func() {
		log.Printf("Polymr router listening on %s:%s", bind, port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			notify.Shutdown("server error: " + err.Error())
			log.Fatalf("server error: %v", err)
		}
	}()

	// Slack runs in Socket Mode — outbound websocket only, no inbound webhook.
	smCtx, smCancel := context.WithCancel(context.Background())
	defer smCancel()
	go func() {
		err := slack.RunSocketMode(smCtx, manager)
		if err == slack.ErrSocketModeNotConfigured {
			log.Printf("[slack] SLACK_APP_TOKEN not set — Socket Mode disabled")
			return
		}
		if err != nil && err != context.Canceled {
			log.Printf("[slack] socket mode terminated: %v", err)
		}
	}()

	notify.Startup()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	log.Printf("Shutting down (signal: %v)...", sig)
	smCancel()
	notify.Shutdown(sig.String())
}
