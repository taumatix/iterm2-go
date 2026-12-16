package iterm2

import (
	"context"
	"errors"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// OpenStatusBarPopover opens a popover from a status-bar component in this session, showing html in a content area of
// width by height points. identifier is the component's, as given to [StatusBarComponent]. An unknown component is a
// *StatusError with status INVALID_IDENTIFIER, and one that is not on screen (hidden by the layout, in an unselected
// tab or in a buried session) is one with status NOT_VISIBLE, which api.proto added on 2026-12-16. api.proto does not say whether the component must have been registered by
// this connection, or which HTML iTerm2 draws; neither has been run against a real iTerm2.
func (s *Session) OpenStatusBarPopover(ctx context.Context, identifier, html string, width, height int32) error {
	if identifier == "" || html == "" {
		return errors.New("iterm2: OpenStatusBarPopover needs a component identifier and some HTML")
	}
	if width <= 0 || height <= 0 {
		return errors.New("iterm2: OpenStatusBarPopover needs a positive width and height")
	}
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_StatusBarComponentRequest{StatusBarComponentRequest: &apipb.StatusBarComponentRequest{
			Identifier: proto.String(identifier),
			Request: &apipb.StatusBarComponentRequest_OpenPopover_{OpenPopover: &apipb.StatusBarComponentRequest_OpenPopover{
				SessionId: proto.String(s.ID),
				Html:      proto.String(html),
				Size:      &apipb.Size{Width: proto.Int32(width), Height: proto.Int32(height)},
			}},
		}},
	})
	if err != nil {
		return err
	}
	return checkStatus("Session.OpenStatusBarPopover", resp.GetStatusBarComponentResponse().GetStatus())
}
