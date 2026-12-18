package config

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestStudyConfigExit(t *testing.T) {
	if path := os.Getenv("PIX_STUDY_CHILD"); path != "" {
		InitConfig(path)
		if GetConfig().Http.Port != 0 {
			t.Fatal("missing port must be zero")
		}
		return
	}
	for _, body := range []string{"", "http: [", "http: {port: invalid}", "http: {}"} {
		path := filepath.Join(t.TempDir(), "test.yaml")
		if body != "" {
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestStudyConfigExit$")
		cmd.Env = append(os.Environ(), "PIX_STUDY_CHILD="+path)
		out, err := cmd.CombinedOutput()
		if body == "http: {}" {
			if err != nil {
				t.Errorf("control failed: %v %s", err, out)
			}
			continue
		}
		if err == nil || len(out) == 0 || bytes.Contains(out, []byte("panic:")) || bytes.Contains(out, []byte("--- FAIL")) {
			t.Errorf("want clean nonzero process exit with diagnostics, got %v %s", err, out)
		}
	}
}
