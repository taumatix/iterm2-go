package iterm2

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// Profile holds profile properties by name, each as the JSON iTerm2 sent it: a string such as "Name"
// arrives quoted. [SetProfilePropertyRequest] in api.proto lists the names.
type Profile map[string]json.RawMessage

// GUID is the profile's "Guid" property, or "" if it was not asked for.
func (p Profile) GUID() string { return p.text("Guid") }

// Name is the profile's "Name" property, or "" if it was not asked for.
func (p Profile) Name() string { return p.text("Name") }

func (p Profile) text(key string) string {
	var s string
	if raw, ok := p[key]; ok && json.Unmarshal(raw, &s) == nil {
		return s
	}
	return ""
}

func profileFrom(properties []*apipb.ProfileProperty) Profile {
	out := make(Profile, len(properties))
	for _, prop := range properties {
		out[prop.GetKey()] = json.RawMessage(prop.GetJsonValue())
	}
	return out
}

// ListProfiles returns iTerm2's profiles. guids limits the answer to those profiles, and none means
// all of them. properties limits what each profile carries, and none means every property, which is a
// lot: name the ones you read.
func (c api) ListProfiles(ctx context.Context, guids []string, properties ...string) ([]Profile, error) {
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_ListProfilesRequest{ListProfilesRequest: &apipb.ListProfilesRequest{
			Guids:      guids,
			Properties: properties,
		}},
	})
	if err != nil {
		return nil, err
	}
	var out []Profile
	for _, p := range resp.GetListProfilesResponse().GetProfiles() {
		out = append(out, profileFrom(p.GetProperties()))
	}
	return out, nil
}

// ProfileProperties reads properties of the profile this session is using, as the session holds it: a
// change made to the session alone shows, one made to the stored profile since the session began may
// not. With no keys, every property comes back.
func (s *Session) ProfileProperties(ctx context.Context, keys ...string) (Profile, error) {
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_GetProfilePropertyRequest{GetProfilePropertyRequest: &apipb.GetProfilePropertyRequest{
			Session: proto.String(s.ID),
			Keys:    keys,
		}},
	})
	if err != nil {
		return nil, err
	}
	got := resp.GetGetProfilePropertyResponse()
	if err := checkStatus("Session.ProfileProperties", got.GetStatus()); err != nil {
		return nil, err
	}
	return profileFrom(got.GetProperties()), nil
}

// assignments turns values into the key and JSON pairs a SetProfilePropertyRequest carries, sorted
// by key so the same call always sends the same request.
func assignments(values map[string]any) ([]*apipb.SetProfilePropertyRequest_Assignment, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("iterm2: no profile properties to set")
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]*apipb.SetProfilePropertyRequest_Assignment, 0, len(keys))
	for _, key := range keys {
		encoded, err := json.Marshal(values[key])
		if err != nil {
			return nil, fmt.Errorf("iterm2: encoding profile property %q: %w", key, err)
		}
		out = append(out, &apipb.SetProfilePropertyRequest_Assignment{Key: proto.String(key), JsonValue: proto.String(string(encoded))})
	}
	return out, nil
}

// SetProfileProperties changes properties of this session's copy of its profile; the stored profile
// is not modified. Values are encoded as JSON, so a string is quoted for you. The names are in
// SetProfilePropertyRequest in api.proto.
func (s *Session) SetProfileProperties(ctx context.Context, values map[string]any) error {
	list, err := assignments(values)
	if err != nil {
		return err
	}
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_SetProfilePropertyRequest{SetProfilePropertyRequest: &apipb.SetProfilePropertyRequest{
			Target:      &apipb.SetProfilePropertyRequest_Session{Session: s.ID},
			Assignments: list,
		}},
	})
	if err != nil {
		return err
	}
	return checkStatus("Session.SetProfileProperties", resp.GetSetProfilePropertyResponse().GetStatus())
}

// SetProfileProperties changes properties of the stored profiles with these GUIDs, which every
// session using them follows. Values are encoded as JSON. An unknown GUID is a *StatusError with
// status BAD_GUID.
func (c api) SetProfileProperties(ctx context.Context, guids []string, values map[string]any) error {
	if len(guids) == 0 {
		return fmt.Errorf("iterm2: no profile GUIDs to change")
	}
	list, err := assignments(values)
	if err != nil {
		return err
	}
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_SetProfilePropertyRequest{SetProfilePropertyRequest: &apipb.SetProfilePropertyRequest{
			Target:      &apipb.SetProfilePropertyRequest_GuidList_{GuidList: &apipb.SetProfilePropertyRequest_GuidList{Guids: guids}},
			Assignments: list,
		}},
	})
	if err != nil {
		return err
	}
	return checkStatus("Conn.SetProfileProperties", resp.GetSetProfilePropertyResponse().GetStatus())
}
