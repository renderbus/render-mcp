// Command renderbus-mcp exposes read-only rft queries over standard input and output.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"renderbus-mcp/internal/cliadapter"
	"renderbus-mcp/internal/server"
	"renderbus-mcp/internal/tools"
)

func main() {
	path := flag.String("rft", os.Getenv("RFT_CLI_PATH"), "absolute path to a trusted rft executable")
	timeout := flag.Duration("timeout", 30*time.Second, "per-call deadline (1s to 2m)")
	version := flag.Bool("version", false, "print the bridge version and exit")
	flag.Parse()
	if *version {
		fmt.Println(server.Version)
		return
	}
	if flag.NArg() != 0 || *timeout < time.Second || *timeout > 2*time.Minute {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	service := tools.Service{Run: cliadapter.New(*path)}
	if err := server.Serve(ctx, os.Stdin, os.Stdout, service, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, "MCP stdio transport ended with an error")
		os.Exit(1)
	}
}
