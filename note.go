package iterm2

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// SessionNote is the note iTerm2 shows with a session: the "session_note" property of api.proto.
type SessionNote struct {
	Text      string `json:"text"`
	Visible   bool   `json:"visible"`
	Collapsed bool   `json:"collapsed"`
}

// SessionNoteUpdate is a change to a session's note. A field left nil keeps its current value, which
// is how api.proto reads a partial "session_note" object.
type SessionNoteUpdate struct {
	Text      *string
	Visible   *bool
	Collapsed *bool
}

func (u SessionNoteUpdate) MarshalJSON() ([]byte, error) {
	part := map[string]any{}
	if u.Text != nil {
		part["text"] = *u.Text
	}
	if u.Visible != nil {
		part["visible"] = *u.Visible
	}
	if u.Collapsed != nil {
		part["collapsed"] = *u.Collapsed
	}
	return json.Marshal(part)
}

// Note reads the session's note.
func (s *Session) Note(ctx context.Context) (SessionNote, error) {
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_GetPropertyRequest{GetPropertyRequest: &apipb.GetPropertyRequest{
			Identifier: &apipb.GetPropertyRequest_SessionId{SessionId: s.ID},
			Name:       proto.String("session_note"),
		}},
	})
	if err != nil {
		return SessionNote{}, err
	}
	got := resp.GetGetPropertyResponse()
	if err := checkStatus("Session.Note", got.GetStatus()); err != nil {
		return SessionNote{}, err
	}
	var note SessionNote
	if err := json.Unmarshal([]byte(got.GetJsonValue()), &note); err != nil {
		return SessionNote{}, fmt.Errorf("iterm2: reading the session note: %w", err)
	}
	return note, nil
}

// SetNote changes the session's note. Only the fields set in update are sent.
func (s *Session) SetNote(ctx context.Context, update SessionNoteUpdate) error {
	body, err := json.Marshal(update)
	if err != nil {
		return err
	}
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_SetPropertyRequest{SetPropertyRequest: &apipb.SetPropertyRequest{
			Identifier: &apipb.SetPropertyRequest_SessionId{SessionId: s.ID},
			Name:       proto.String("session_note"),
			JsonValue:  proto.String(string(body)),
		}},
	})
	if err != nil {
		return err
	}
	return checkStatus("Session.SetNote", resp.GetSetPropertyResponse().GetStatus())
}
