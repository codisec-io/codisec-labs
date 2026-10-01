package cmd

import "testing"

func TestWrapPreservaCodigo(t *testing.T) {
	got := wrap("Esqueleto:\n- hosts: all\n  tasks:\n    - name: x", "    ", 76)
	want := "    Esqueleto:\n      - hosts: all\n        tasks:\n          - name: x"
	if got != want {
		t.Errorf("wrap =\n%s\nqueria\n%s", got, want)
	}
}

func TestWrapQuebraTexto(t *testing.T) {
	got := wrap("aaa bbb ccc", "  ", 9)
	if got != "  aaa bbb\n  ccc" {
		t.Errorf("wrap = %q", got)
	}
}

func TestWrapNaoQuebraCodigoEntreCrases(t *testing.T) {
	got := wrap("rode `cd /app/repo && gitleaks detect | tee /app/evidencias/x.txt` agora", "", 20)
	want := "rode\n`cd /app/repo && gitleaks detect | tee /app/evidencias/x.txt`\nagora"
	if got != want {
		t.Errorf("wrap = %q, queria %q", got, want)
	}
}
