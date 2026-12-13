package iterm2

import (
	"context"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// Screenshot returns a PNG image of the session's current screen, as api.proto describes it. A failure iTerm2 reports
// (an unknown session, a malformed request, an internal error) is a *StatusError. An OK answer that carries no image
// is an *APIError, since api.proto says the image is set when the status is OK.
func (s *Session) Screenshot(ctx context.Context) ([]byte, error) {
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_ScreenshotRequest{ScreenshotRequest: &apipb.ScreenshotRequest{Session: proto.String(s.ID)}},
	})
	if err != nil {
		return nil, err
	}
	body := resp.GetScreenshotResponse()
	if err := checkStatus("Session.Screenshot", body.GetStatus()); err != nil {
		return nil, err
	}
	if len(body.GetPng()) == 0 {
		return nil, &APIError{Message: "Screenshot: iTerm2 answered OK without an image"}
	}
	return body.GetPng(), nil
}
