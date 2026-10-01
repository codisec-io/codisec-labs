package progress

import (
	"path/filepath"
	"testing"
)

func TestParseValidated(t *testing.T) {
	got := ParseValidated("validado-recon\nvalidado-fix-s3\noutro-arquivo\n")
	if !got["recon"] || !got["fix-s3"] || len(got) != 2 {
		t.Errorf("ParseValidated = %v", got)
	}
}

func TestHintStatePersiste(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pistas.json")
	hintFile = func() (string, error) { return path, nil }

	st, err := LoadHints()
	if err != nil || st.Shown("lab", "t1") != 0 {
		t.Fatalf("estado inicial = %v, %v", st, err)
	}
	st.SetShown("lab", "t1", 2)
	if err := st.Save(); err != nil {
		t.Fatal(err)
	}
	again, err := LoadHints()
	if err != nil || again.Shown("lab", "t1") != 2 || again.Shown("lab", "t2") != 0 {
		t.Errorf("depois de salvar = %v, %v", again, err)
	}
}
