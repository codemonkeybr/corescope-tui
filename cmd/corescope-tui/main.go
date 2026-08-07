// Command corescope-tui is a lightweight terminal client for CoreScope
// (https://github.com/Kpa-clawbot/CoreScope), a MeshCore packet analyzer.
// It connects to any CoreScope instance's public REST + WebSocket API and
// renders the live map, node list, observer list, live packet feed and
// basic RF/topology analytics without a browser engine.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/store"
	"github.com/tesso/corescope-tui/internal/ui"
)

const defaultURL = "https://analyzer.00id.net"

func main() {
	baseURL := flag.String("url", defaultURL, "CoreScope instance base URL")
	restTimeout := flag.Duration("timeout", 15*time.Second, "REST request timeout (per attempt; one automatic retry is always made)")
	packetBuffer := flag.Int("buffer", 500, "max packets kept in the live feed ring buffer")
	debugLog := flag.String("debug", "", "write connection/request diagnostics to this file (empty disables logging)")
	flag.Parse()

	wsURL, err := toWebSocketURL(*baseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid -url:", err)
		os.Exit(1)
	}

	rest := client.NewREST(*baseURL, *restTimeout)
	ws := client.NewWSClient(wsURL)
	st := store.NewState(*packetBuffer)

	if *debugLog != "" {
		f, err := os.OpenFile(*debugLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid -debug path:", err)
			os.Exit(1)
		}
		defer f.Close()
		logger := log.New(f, "", log.LstdFlags|log.Lmicroseconds)
		rest.Log = logger
		ws.Log = logger
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go ws.Run(ctx)

	model := ui.NewModel(rest, ws, st)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// toWebSocketURL derives the ws(s):// URL CoreScope's server upgrades on
// (the root path, per its Upgrade-header-based routing) from the given
// http(s) base URL.
func toWebSocketURL(base string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "https":
		u.Scheme = "wss"
	case "http":
		u.Scheme = "ws"
	default:
		return "", fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	u.Path = "/"
	return u.String(), nil
}
