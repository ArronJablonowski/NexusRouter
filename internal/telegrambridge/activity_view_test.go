package telegrambridge

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ArronJablonowski/NexusRouter/internal/config"
)

func TestActivityViewBoundsAndProjectsPrivateFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	cfg := config.Telegram{Enabled: true, StateDirectory: dir, ModelID: "local-model"}
	path := filepath.Join(dir, activityFilename)
	line := `{"time":"2026-12-07T16:57:21Z","event":"reply_confirmed","model_id":"local-model","update_id":42,"reply_chunk":1,"text":"secret fixture"}` + "\n"
	wrong := strings.Replace(line, "local-model", "private-stray-value", 1)
	raw := strings.Repeat(line, 3000) + wrong + "{\n" + line + "{"
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	page, err := ReadActivity(context.Background(), cfg)
	if err != nil || page.Validate() != nil || !page.Skipped || !page.Limited || len(page.Items) != 500 ||
		page.Items[0].Event != "reply_confirmed" || *page.Items[0].Update != 42 {
		t.Fatal("unexpected bounded activity projection", err, len(page.Items))
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadActivity(context.Background(), cfg); err != errActivity {
		t.Fatal("reader accepted publicly readable log", err)
	}
	if err := os.Rename(path, path+".target"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path+".target", path); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadActivity(context.Background(), cfg); err != errActivity {
		t.Fatal("reader followed log symlink", err)
	}
	cfg.Enabled = false
	if page, err = ReadActivity(context.Background(), cfg); err != nil || page.Enabled || len(page.Items) != 0 {
		t.Fatal("disabled connector accessed the file", err)
	}
}
