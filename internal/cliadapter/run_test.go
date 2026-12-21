package cliadapter

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFakeBackend(t *testing.T) {
	mode := os.Getenv("MCP_TEST_CHILD")
	if mode == "" {
		return
	}
	switch mode {
	case "large":
		fmt.Print(strings.Repeat("x", MaxOutput+1))
	case "slow":
		time.Sleep(8 * time.Second)
	case "ok":
		fmt.Fprint(os.Stderr, "discard me")
		fmt.Print(os.Getenv("RFT_STATS"))
	case "deny":
		os.Exit(4)
	}
	os.Exit(0)
}
func TestProcessBoundary(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	run := New(path)
	for _, tc := range []struct {
		mode string
		want int
	}{{"large", TooLarge}, {"slow", Stopped}, {"ok", 0}, {"deny", 4}} {
		t.Run(tc.mode, func(t *testing.T) {
			t.Setenv("MCP_TEST_CHILD", tc.mode)
			timeout := 15 * time.Second
			if tc.mode == "slow" {
				timeout = 200 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			got, n := run(ctx, []string{"-test.run=^TestFakeBackend$"})
			if n != tc.want || tc.mode == "ok" && string(got) != "0" {
				t.Fatalf("exit %d size %d", n, len(got))
			}
		})
	}
}
func TestRequireAbsolute(t *testing.T) {
	for _, p := range []string{"", "rft", "./rft", t.TempDir()} {
		if _, n := New(p)(context.Background(), nil); n != Missing {
			t.Fatal("unexpected launch")
		}
	}
}
