// Package cliadapter owns the executable boundary. Only tools builds argv.
package cliadapter

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const MaxOutput = 2 << 20

type limitedBuffer struct {
	buffer   bytes.Buffer
	cancel   context.CancelFunc
	overflow bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.buffer.Len()+len(p) > MaxOutput {
		b.overflow = true
		b.cancel()
		return 0, errors.New("output limit")
	}
	return b.buffer.Write(p)
}

// New never searches PATH. A missing backend does not prevent discovery.
func New(path string) func(context.Context, []string) ([]byte, int) {
	return func(ctx context.Context, argv []string) ([]byte, int) {
		if !filepath.IsAbs(path) || (runtime.GOOS == "windows" && (!strings.EqualFold(filepath.Ext(path), ".exe") || strings.HasPrefix(filepath.Clean(path), `\\`))) {
			return nil, Missing
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return nil, Missing
		}
		child, cancel := context.WithCancel(ctx)
		defer cancel()
		buf := &limitedBuffer{cancel: cancel}
		cmd := exec.CommandContext(child, path, argv...)
		cmd.WaitDelay = time.Second
		cmd.Stdout = buf
		// A nil stdin and stderr connect to the null device. Do not relay backend logs.
		cmd.Env = append(os.Environ(), "RFT_STATS=0")
		err = cmd.Run()
		if buf.overflow {
			return nil, TooLarge
		}
		if ctx.Err() != nil {
			return nil, Stopped
		}
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) && exit.ExitCode() > 0 {
				return buf.buffer.Bytes(), exit.ExitCode()
			}
			if cmd.Process == nil {
				return nil, Missing
			}
			return nil, Failed
		}
		return buf.buffer.Bytes(), 0
	}
}

const (
	Missing = -1 - iota
	TooLarge
	Stopped
	Failed
)
