package push

import (
	"context"

	"github.com/joeltcook93/ftp-surf/internal/apns"
)

// APNsSender adapts *apns.Sender to the push.Sender interface.
type APNsSender struct {
	S *apns.Sender
}

func (a APNsSender) Platform() string { return "apns" }

func (a APNsSender) Send(ctx context.Context, token string, p Payload) SendResult {
	payload := apns.APSPayload{
		Title: p.Title,
		Body:  p.Body,
		Extra: map[string]any{"target_ts": p.TargetTs.Unix()},
	}
	resp, err := a.S.Send(ctx, token, payload)
	if err != nil {
		return SendResult{Err: err}
	}
	return SendResult{
		OK:          resp.OK(),
		RemoveToken: resp.ShouldRemoveToken(),
		Reason:      resp.Reason,
	}
}
