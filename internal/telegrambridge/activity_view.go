package telegrambridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/ArronJablonowski/NexusRouter/internal/config"
	"github.com/ArronJablonowski/NexusRouter/webui"
)

const activityReadBytes = 256 << 10

// ReadActivity only reads the configured private file and projects known
// metadata fields. It never returns raw lines, filesystem paths or errors.
func ReadActivity(ctx context.Context, cfg config.Telegram) (webui.TelegramActivityPage, error) {
	page := webui.TelegramActivityPage{
		Version: webui.ContractVersion, Enabled: cfg.Enabled, Items: []webui.TelegramActivityEntry{},
	}
	if !cfg.Enabled {
		return page, nil
	}
	info, err := os.Lstat(cfg.StateDirectory)
	if errors.Is(err, os.ErrNotExist) {
		return page, nil
	}
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return page, errActivity
	}
	root, err := os.OpenRoot(cfg.StateDirectory)
	if err != nil {
		return page, errActivity
	}
	defer root.Close()
	actual, err := root.Stat(".")
	if err != nil || !os.SameFile(info, actual) {
		return page, errActivity
	}
	log, err := root.Lstat(activityFilename)
	if errors.Is(err, os.ErrNotExist) {
		return page, nil
	}
	if err != nil || !log.Mode().IsRegular() || log.Mode().Perm() != 0600 {
		return page, errActivity
	}
	file, err := root.Open(activityFilename)
	if err != nil {
		return page, errActivity
	}
	defer file.Close()
	actual, err = file.Stat()
	if err != nil || !os.SameFile(log, actual) || actual.Mode().Perm() != 0600 || ctx.Err() != nil {
		return page, errActivity
	}
	start := max(0, actual.Size()-activityReadBytes)
	raw, err := io.ReadAll(io.NewSectionReader(file, start, actual.Size()-start))
	if err != nil || ctx.Err() != nil {
		return page, errActivity
	}
	page.Limited = start > 0
	// Drop an initial partial line and defer an unfinished last line until refresh.
	if start > 0 {
		_, raw, _ = bytes.Cut(raw, []byte("\n"))
	}
	lines := bytes.Split(raw, []byte("\n"))
	for i := len(lines) - 2; i >= 0; i-- {
		if len(page.Items) == webui.TelegramActivityLimit {
			page.Limited = true
			break
		}
		var item webui.TelegramActivityEntry
		if len(lines[i]) > 2048 || json.Unmarshal(lines[i], &item) != nil ||
			item.Model != cfg.ModelID || item.Validate() != nil {
			page.Skipped = true
			continue
		}
		page.Items = append(page.Items, item)
	}
	return page, nil
}
