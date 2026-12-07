package telegrambridge

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ArronJablonowski/NexusRouter/connectors/telegram"
)

func TestActivityRecordsMetadataAndDeliveryAcrossRestart(t *testing.T) {
	b, api, backend, dir := fixture(t)
	defer func() { b.store.close() }()
	log, err := openActivity(b.store.root)
	if err != nil {
		t.Fatal(err)
	}
	b.activity = log
	b.model = "local-model"
	api.updates = []telegram.Update{
		update(1, 8, "unauthorized private text"),
		update(2, 7, "owner private text"),
	}
	step(t, b)
	step(t, b)
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	b.store.close()
	b.store, err = openStore(dir, "identity")
	if err != nil {
		t.Fatal(err)
	}
	b.activity, err = openActivity(b.store.root)
	if err != nil {
		t.Fatal(err)
	}
	defer b.activity.Close()
	step(t, b)
	if backend.calls != 1 || len(api.sent) != 1 {
		t.Fatal("restart duplicated inference or delivery")
	}
	path := filepath.Join(dir, activityFilename)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, omitted := range []string{"unauthorized private text", "owner private text", "answer", "chat_id", "user_id"} {
		if bytes.Contains(raw, []byte(omitted)) {
			t.Fatalf("private data found in activity log: %s", omitted)
		}
	}
	var got []string
	for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
		var event activityEvent
		if err := json.Unmarshal(line, &event); err != nil || event.Time.IsZero() ||
			event.Model != "local-model" || event.Update == nil {
			t.Fatalf("invalid activity event: %s (%v)", line, err)
		}
		got = append(got, event.Event)
	}
	want := []string{"update_rejected", "update_received", "model_submitted", "model_finished",
		"reply_attempted", "reply_confirmed", "update_finished"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("activity events: got %v, want %v", got, want)
	}
	if f, err := os.Stat(path); err != nil || f.Mode().Perm() != 0600 {
		t.Fatal("activity log is not owner-only", err)
	}
}

func TestActivityRejectsUnsafeFileAndStopsBeforeDispatch(t *testing.T) {
	b, api, backend, dir := fixture(t)
	defer b.store.close()
	path := filepath.Join(dir, activityFilename)
	target := filepath.Join(dir, "other")
	if err := os.WriteFile(target, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	if _, err := openActivity(b.store.root); err != errActivity {
		t.Fatal("accepted a symlink", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	log, err := openActivity(b.store.root)
	if err != nil {
		t.Fatal(err)
	}
	b.activity = log
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	api.updates = []telegram.Update{update(1, 7, "owner text")}
	if err := b.step(context.Background()); err != errActivity ||
		b.store.value.Pending != nil || b.store.value.Offset != 0 ||
		backend.calls != 0 || len(api.sent) != 0 {
		t.Fatal("activity failure permitted side effects or advanced intake", err)
	}
}

func TestActivityDoesNotConfirmUncertainReply(t *testing.T) {
	b, api, _, dir := fixture(t)
	defer b.store.close()
	var err error
	b.activity, err = openActivity(b.store.root)
	if err != nil {
		t.Fatal(err)
	}
	defer b.activity.Close()
	api.updates = []telegram.Update{update(1, 7, "/help")}
	api.fail = true
	if err := b.step(context.Background()); err != ErrUncertain || !b.store.value.Pending.Sending {
		t.Fatal("delivery uncertainty did not remain pending", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, activityFilename))
	if err != nil || !bytes.Contains(data, []byte("delivery_uncertain")) ||
		bytes.Contains(data, []byte("reply_confirmed")) || bytes.Contains(data, []byte("lost acknowledgement")) {
		t.Fatal("activity log did not preserve delivery uncertainty", err)
	}
}
