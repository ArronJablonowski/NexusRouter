package webui

import "time"

const TelegramActivityLimit = 500

// TelegramActivityPage is a bounded projection of the local activity file.
type TelegramActivityPage struct {
	Version int                     `json:"version"`
	Enabled bool                    `json:"enabled"`
	Limited bool                    `json:"limited"`
	Skipped bool                    `json:"skipped"`
	Items   []TelegramActivityEntry `json:"items"`
}

type TelegramActivityEntry struct {
	Time    time.Time `json:"time"`
	Event   string    `json:"event"`
	Update  *int64    `json:"update_id,omitempty"`
	Model   string    `json:"model_id"`
	Chunk   int       `json:"reply_chunk,omitempty"`
	Outcome string    `json:"outcome,omitempty"`
}

func (p TelegramActivityPage) Validate() error {
	if p.Version != ContractVersion || p.Items == nil || len(p.Items) > TelegramActivityLimit ||
		(!p.Enabled && (len(p.Items) != 0 || p.Limited || p.Skipped)) {
		return ErrContract
	}
	for _, item := range p.Items {
		if item.Validate() != nil {
			return ErrContract
		}
	}
	return nil
}

func (e TelegramActivityEntry) Validate() error {
	if !validBrowserTime(e.Time) || requireText(e.Model, 128) != nil ||
		(e.Update != nil && (*e.Update < 0 || *e.Update > 1<<53-1)) || e.Chunk < 0 || e.Chunk > 8 {
		return ErrContract
	}
	switch e.Event {
	case "connector_started", "connector_stopped", "model_submitted", "poll_failed",
		"reply_attempted", "reply_confirmed", "state_failed", "status_failed",
		"submission_failed", "update_finished":
		if e.Outcome == "" {
			return nil
		}
	case "delivery_uncertain":
		if e.Outcome == "" || e.Outcome == "recovered_intent" {
			return nil
		}
	case "update_received":
		switch e.Outcome {
		case "text", "help", "new_conversation", "invalid_text", "unsupported_input":
			return nil
		}
	case "update_rejected":
		switch e.Outcome {
		case "invalid_update_id", "unauthorized_or_unsupported", "authorization_revoked":
			return nil
		}
	case "model_finished":
		switch e.Outcome {
		case "succeeded", "failed", "canceled":
			return nil
		}
	}
	return ErrContract
}
