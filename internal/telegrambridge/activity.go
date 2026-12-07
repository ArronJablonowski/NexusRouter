package telegrambridge

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

const activityFilename = "activity.jsonl"

var errActivity = errors.New("Telegram activity log unavailable; connector stopped")

// Activity is deliberately metadata-only. Updates, request results and errors
// from Telegram may contain credentials or private message text.
type activityEvent struct {
	Time       time.Time `json:"time"`
	Event      string    `json:"event"`
	Update     *int64    `json:"update_id,omitempty"`
	Model      string    `json:"model_id,omitempty"`
	Submission string    `json:"submission_id,omitempty"`
	Task       string    `json:"task_id,omitempty"`
	Chunk      int       `json:"reply_chunk,omitempty"`
	Outcome    string    `json:"outcome,omitempty"`
}

func openActivity(root *os.Root) (*os.File, error) {
	info, err := root.Lstat(activityFilename)
	flags := os.O_WRONLY | os.O_APPEND
	if errors.Is(err, os.ErrNotExist) {
		flags |= os.O_CREATE | os.O_EXCL
	} else if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		return nil, errActivity
	}
	f, err := root.OpenFile(activityFilename, flags, 0600)
	if err != nil {
		return nil, errActivity
	}
	actual, err := f.Stat()
	if err != nil || !actual.Mode().IsRegular() || actual.Mode().Perm() != 0600 ||
		(info != nil && !os.SameFile(info, actual)) {
		f.Close()
		return nil, errActivity
	}
	if info == nil {
		dir, err := root.Open(".")
		if err == nil {
			err = dir.Sync()
			dir.Close()
		}
		if err != nil {
			f.Close()
			return nil, errActivity
		}
	}
	return f, nil
}

func (b *bridge) record(event activityEvent) error {
	if b.activity == nil {
		return nil
	}
	event.Time = time.Now().UTC()
	event.Model = b.model
	if err := json.NewEncoder(b.activity).Encode(event); err != nil {
		return errActivity
	}
	if err := b.activity.Sync(); err != nil {
		return errActivity
	}
	return nil
}

// recordFailure preserves the original control flow after a successful log write.
func (b *bridge) recordFailure(event activityEvent, original error) error {
	if err := b.record(event); err != nil {
		return err
	}
	return original
}
