package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/terracode/pos-device-bridge/internal/agent"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/tray"
)

func main() {
	dev := flag.Bool("dev", false, "enable development console messages")
	flag.Parse()
	path, err := config.Path()
	if err != nil {
		fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		fatal(err)
	}
	if err = config.EnsureAdminToken(&cfg); err != nil {
		fatal(err)
	}
	if err = config.Save(path, cfg); err != nil {
		fatal(err)
	}
	rt, err := agent.NewRuntime(cfg, path)
	if err != nil {
		fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *dev {
		fmt.Printf("POS Device Bridge agent: http://%s/v1/health\n", cfg.Address)
	}
	type result struct {
		component string
		err       error
	}
	resultC := make(chan result, 2)
	go func() { resultC <- result{"runtime", rt.Run(ctx)} }()
	go func() {
		resultC <- result{"tray", tray.Run(ctx, path, cfg, rt.DiscoverWindowsPrinters, rt.SetPermissionMode)}
	}()
	res := <-resultC
	if res.component == "tray" && res.err != nil && ctx.Err() == nil {
		if *dev {
			fmt.Fprintln(os.Stderr, "posbridge-agent: tray unavailable; continuing without it:", res.err)
		}
		res = <-resultC
	}
	if res.err != nil && ctx.Err() == nil {
		stop()
		fatal(res.err)
	}
	stop()
}
func fatal(err error) { fmt.Fprintln(os.Stderr, "posbridge-agent:", err); os.Exit(1) }
