package iterm2

import (
	"context"
	"encoding/json"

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
