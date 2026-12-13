package iterm2

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// Restart restarts the session's command. With onlyIfExited a session whose command is still running is left alone
// and the answer is a *StatusError with status SESSION_NOT_RESTARTABLE; without it a running command is killed and
// started again. Some sessions, tmux integration sessions among them, cannot be restarted, and answer the same way.
func (s *Session) Restart(ctx context.Context, onlyIfExited bool) error {
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_RestartSessionRequest{RestartSessionRequest: &apipb.RestartSessionRequest{
			SessionId:    proto.String(s.ID),
			OnlyIfExited: proto.Bool(onlyIfExited),
		}},
	})
	if err != nil {
		return err
	}
	return checkStatus("Session.Restart", resp.GetRestartSessionResponse().GetStatus())
}

// Inject writes data into the sessions' terminals as though the running program had produced it, which is how
// api.proto puts it. To send text as the user's typing, use SendText. A session id that iTerm2 cannot find is a *StatusError with status SESSION_NOT_FOUND, named in the error. api.proto gives one status per
// session id and does not say whether the other sessions were written to when one is missing.
func (c api) Inject(ctx context.Context, data []byte, sessionIDs ...string) error {
	if len(sessionIDs) == 0 {
		return errors.New("iterm2: Inject needs at least one session id")
	}
	if len(data) == 0 {
		return errors.New("iterm2: Inject needs something to send")
	}
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_InjectRequest{InjectRequest: &apipb.InjectRequest{
			SessionId: sessionIDs,
			Data:      data,
		}},
	})
	if err != nil {
		return err
	}
	statuses := resp.GetInjectResponse().GetStatus()
	if len(statuses) != len(sessionIDs) {
		return &APIError{Message: fmt.Sprintf("Inject: asked for %d sessions, iTerm2 answered with %d statuses", len(sessionIDs), len(statuses))}
	}
	var failed []error
	for i, status := range statuses {
		if err := checkStatus("Conn.Inject", status); err != nil {
			failed = append(failed, fmt.Errorf("session %s: %w", sessionIDs[i], err))
		}
	}
	return errors.Join(failed...)
}

// Inject writes data into this session's terminal as though the running program had produced it. See
// [Conn.Inject].
func (s *Session) Inject(ctx context.Context, data []byte) error {
	return s.conn.Inject(ctx, data, s.ID)
}
