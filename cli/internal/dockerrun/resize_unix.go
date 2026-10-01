//go:build !windows

package dockerrun

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

// watchResize chama apply com o novo tamanho a cada SIGWINCH do
// terminal local, até ctx ser cancelado.
func watchResize(ctx context.Context, fd int, apply func(width, height int)) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGWINCH)
	defer signal.Stop(sigCh)
	for {
		select {
		case <-ctx.Done():
			return
		case <-sigCh:
			if w, h, err := term.GetSize(fd); err == nil && w > 0 && h > 0 {
				apply(w, h)
			}
		}
	}
}
