package iterm2

import (
	"context"

	"github.com/taumatix/iterm2-go/apipb"
)

// FocusState returns notifications that together describe the state of focus: api.proto says they "completely describe
// the state of every tab and window and the application itself". They are the same [apipb.FocusChangedNotification]
// values a focus subscription delivers, so code that handles those handles these. api.proto does not say how to apply
// them or in what order.
func (c api) FocusState(ctx context.Context) ([]*apipb.FocusChangedNotification, error) {
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_FocusRequest{FocusRequest: &apipb.FocusRequest{}},
	})
	if err != nil {
		return nil, err
	}
	return resp.GetFocusResponse().GetNotifications(), nil
}
