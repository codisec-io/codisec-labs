package dockerrun

import (
	"context"
	"errors"
	"testing"
)

func TestInitialResizeTentaDeNovoAteOExecAceitar(t *testing.T) {
	calls := 0
	var got [2]int
	resize := func(_ context.Context, w, h int) error {
		calls++
		if calls < 3 {
			return errors.New("exec ainda não está rodando")
		}
		got = [2]int{w, h}
		return nil
	}
	initialResize(context.Background(), resize, 113, 37)
	if calls != 3 || got != [2]int{113, 37} {
		t.Errorf("calls=%d got=%v; queria 3 tentativas e 113x37", calls, got)
	}
}

func TestInitialResizeNuncaEnviaZero(t *testing.T) {
	for _, size := range [][2]int{{0, 0}, {80, 0}, {0, 24}} {
		initialResize(context.Background(), func(context.Context, int, int) error {
			t.Fatalf("resize enviado com %v", size)
			return nil
		}, size[0], size[1])
	}
}

func TestInitialResizeDesisteDepoisDeDezTentativas(t *testing.T) {
	calls := 0
	initialResize(context.Background(), func(context.Context, int, int) error {
		calls++
		return errors.New("falhou")
	}, 80, 24)
	if calls != 10 {
		t.Errorf("calls=%d, queria 10", calls)
	}
}
