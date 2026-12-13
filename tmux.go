package iterm2

import (
	"context"
	"errors"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// TmuxConnection is one of iTerm2's tmux integration connections and the session that owns it.
type TmuxConnection struct {
	ID              string
	OwningSessionID string
}

// TmuxConnections lists iTerm2's tmux integration connections.
func (c api) TmuxConnections(ctx context.Context) ([]TmuxConnection, error) {
	resp, err := c.tmux(ctx, "Conn.TmuxConnections", &apipb.TmuxRequest{
		Payload: &apipb.TmuxRequest_ListConnections_{ListConnections: &apipb.TmuxRequest_ListConnections{}},
	})
	if err != nil {
		return nil, err
	}
	var out []TmuxConnection
	for _, conn := range resp.GetListConnections().GetConnections() {
		out = append(out, TmuxConnection{ID: conn.GetConnectionId(), OwningSessionID: conn.GetOwningSessionId()})
	}
	return out, nil
}

// TmuxCommand sends a tmux command over a connection and returns its output. api.proto says the output is unset when
// an error occurred, and that is an *APIError here. An unknown connection is a *StatusError with status
// INVALID_CONNECTION_ID.
func (c api) TmuxCommand(ctx context.Context, connectionID, command string) (string, error) {
	if connectionID == "" || command == "" {
		return "", errors.New("iterm2: TmuxCommand needs a connection id and a command")
	}
	resp, err := c.tmux(ctx, "Conn.TmuxCommand", &apipb.TmuxRequest{
		Payload: &apipb.TmuxRequest_SendCommand_{SendCommand: &apipb.TmuxRequest_SendCommand{
			ConnectionId: proto.String(connectionID), Command: proto.String(command),
		}},
	})
	if err != nil {
		return "", err
	}
	if resp.GetSendCommand().Output == nil {
		return "", &APIError{Message: "TmuxCommand: iTerm2 gave no output, which api.proto says means an error occurred"}
	}
	return resp.GetSendCommand().GetOutput(), nil
}

// SetTmuxWindowVisible shows or hides a tmux window of a connection. An unknown connection or window is a *StatusError
// with status INVALID_CONNECTION_ID or INVALID_WINDOW_ID.
func (c api) SetTmuxWindowVisible(ctx context.Context, connectionID, windowID string, visible bool) error {
	if connectionID == "" || windowID == "" {
		return errors.New("iterm2: SetTmuxWindowVisible needs a connection id and a window id")
	}
	_, err := c.tmux(ctx, "Conn.SetTmuxWindowVisible", &apipb.TmuxRequest{
		Payload: &apipb.TmuxRequest_SetWindowVisible_{SetWindowVisible: &apipb.TmuxRequest_SetWindowVisible{
			ConnectionId: proto.String(connectionID), WindowId: proto.String(windowID), Visible: proto.Bool(visible),
		}},
	})
	return err
}

// CreateTmuxWindow creates a tmux window on a connection and returns the iTerm2 tab id of the tab showing it. affinity
// is api.proto's field of that name, which it does not explain; "" sends none.
func (c api) CreateTmuxWindow(ctx context.Context, connectionID, affinity string) (string, error) {
	if connectionID == "" {
		return "", errors.New("iterm2: CreateTmuxWindow needs a connection id")
	}
	req := &apipb.TmuxRequest_CreateWindow{ConnectionId: proto.String(connectionID)}
	if affinity != "" {
		req.Affinity = proto.String(affinity)
	}
	resp, err := c.tmux(ctx, "Conn.CreateTmuxWindow", &apipb.TmuxRequest{Payload: &apipb.TmuxRequest_CreateWindow_{CreateWindow: req}})
	if err != nil {
		return "", err
	}
	return resp.GetCreateWindow().GetTabId(), nil
}

func (c api) tmux(ctx context.Context, op string, req *apipb.TmuxRequest) (*apipb.TmuxResponse, error) {
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_TmuxRequest{TmuxRequest: req},
	})
	if err != nil {
		return nil, err
	}
	body := resp.GetTmuxResponse()
	if err := checkStatus(op, body.GetStatus()); err != nil {
		return nil, err
	}
	return body, nil
}
