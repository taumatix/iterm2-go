package iterm2

import (
	"context"
	"errors"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// Arrangements returns the names of iTerm2's saved window arrangements.
func (c api) Arrangements(ctx context.Context) ([]string, error) {
	resp, err := c.arrangement(ctx, "Conn.Arrangements", apipb.SavedArrangementRequest_LIST, "", "")
	if err != nil {
		return nil, err
	}
	return resp.GetNames(), nil
}

// SaveArrangement saves the open windows as a named arrangement. A windowID saves only that window's
// tabs; "" saves every window. What iTerm2 does when the name is already taken is not documented
// in api.proto and has not been checked.
func (c api) SaveArrangement(ctx context.Context, name, windowID string) error {
	if name == "" {
		return errors.New("iterm2: an arrangement needs a name")
	}
	_, err := c.arrangement(ctx, "Conn.SaveArrangement", apipb.SavedArrangementRequest_SAVE, name, windowID)
	return err
}

// RestoreArrangement opens a saved arrangement. With a windowID its tabs are restored into that window;
// with "" its windows are opened. An unknown name is a *StatusError with status ARRANGEMENT_NOT_FOUND.
func (c api) RestoreArrangement(ctx context.Context, name, windowID string) error {
	if name == "" {
		return errors.New("iterm2: an arrangement needs a name")
	}
	_, err := c.arrangement(ctx, "Conn.RestoreArrangement", apipb.SavedArrangementRequest_RESTORE, name, windowID)
	return err
}

func (c api) arrangement(ctx context.Context, op string, action apipb.SavedArrangementRequest_Action, name, windowID string) (*apipb.SavedArrangementResponse, error) {
	req := &apipb.SavedArrangementRequest{Action: action.Enum()}
	if name != "" {
		req.Name = proto.String(name)
	}
	if windowID != "" {
		req.WindowId = proto.String(windowID)
	}
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_SavedArrangementRequest{SavedArrangementRequest: req},
	})
	if err != nil {
		return nil, err
	}
	body := resp.GetSavedArrangementResponse()
	if err := checkStatus(op, body.GetStatus()); err != nil {
		return nil, err
	}
	return body, nil
}
