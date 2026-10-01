//go:build windows

package dockerrun

import (
	"context"
	"time"

	"golang.org/x/term"
)

// watchResize faz polling do tamanho do console — o Windows não tem
// SIGWINCH — e chama apply quando ele muda, até ctx ser cancelado.
func watchResize(ctx context.Context, fd int, apply func(width, height int)) {
	lastW, lastH, _ := term.GetSize(fd)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w, h, err := term.GetSize(fd)
			if err != nil || w <= 0 || h <= 0 || (w == lastW && h == lastH) {
				continue
			}
			lastW, lastH = w, h
			apply(w, h)
		}
	}
}
