package iterm2

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// Preference reads one of iTerm2's global preferences by key and returns its value as JSON. ok is false when no value
// is assigned; api.proto says a value is always present when the preference has a default. The keys are iTerm2's own
// and this package does not list them.
func (c api) Preference(ctx context.Context, key string) (value json.RawMessage, ok bool, err error) {
	if key == "" {
		return nil, false, errors.New("iterm2: a preference needs a key")
	}
	result, err := c.preferenceRequest(ctx, &apipb.PreferencesRequest_Request{
		Request: &apipb.PreferencesRequest_Request_GetPreferenceRequest{GetPreferenceRequest: &apipb.PreferencesRequest_Request_GetPreference{Key: proto.String(key)}},
	})
	if err != nil {
		return nil, false, err
	}
	got, isGet := result.GetResult().(*apipb.PreferencesResponse_Result_GetPreferenceResult_)
	if !isGet {
		return nil, false, wrongPreferenceAnswer("GetPreference", result)
	}
	if got.GetPreferenceResult.JsonValue == nil {
		return nil, false, nil
	}
	return json.RawMessage(got.GetPreferenceResult.GetJsonValue()), true, nil
}

// SetPreference sets one of iTerm2's global preferences. value is encoded as JSON. A value that is not valid JSON
// is a *StatusError with status BAD_JSON, and one that is not legal for a property list INVALID_VALUE.
func (c api) SetPreference(ctx context.Context, key string, value any) error {
	if key == "" {
		return errors.New("iterm2: a preference needs a key")
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("iterm2: encoding preference %q: %w", key, err)
	}
	result, err := c.preferenceRequest(ctx, &apipb.PreferencesRequest_Request{
		Request: &apipb.PreferencesRequest_Request_SetPreferenceRequest{SetPreferenceRequest: &apipb.PreferencesRequest_Request_SetPreference{
			Key: proto.String(key), JsonValue: proto.String(string(encoded)),
		}},
	})
	if err != nil {
		return err
	}
	got, isSet := result.GetResult().(*apipb.PreferencesResponse_Result_SetPreferenceResult_)
	if !isSet {
		return wrongPreferenceAnswer("SetPreference", result)
	}
	return checkStatus("Conn.SetPreference", got.SetPreferenceResult.GetStatus())
}

// DefaultProfile returns the GUID of the profile iTerm2 uses by default.
func (c api) DefaultProfile(ctx context.Context) (string, error) {
	result, err := c.preferenceRequest(ctx, &apipb.PreferencesRequest_Request{
		Request: &apipb.PreferencesRequest_Request_GetDefaultProfileRequest{GetDefaultProfileRequest: &apipb.PreferencesRequest_Request_GetDefaultProfile{}},
	})
	if err != nil {
		return "", err
	}
	got, isGet := result.GetResult().(*apipb.PreferencesResponse_Result_GetDefaultProfileResult_)
	if !isGet {
		return "", wrongPreferenceAnswer("GetDefaultProfile", result)
	}
	return got.GetDefaultProfileResult.GetGuid(), nil
}

// SetDefaultProfile makes the profile with this GUID iTerm2's default. An unknown GUID is a *StatusError with status
// BAD_GUID.
func (c api) SetDefaultProfile(ctx context.Context, guid string) error {
	if guid == "" {
		return errors.New("iterm2: a default profile needs a GUID")
	}
	result, err := c.preferenceRequest(ctx, &apipb.PreferencesRequest_Request{
		Request: &apipb.PreferencesRequest_Request_SetDefaultProfileRequest{SetDefaultProfileRequest: &apipb.PreferencesRequest_Request_SetDefaultProfile{Guid: proto.String(guid)}},
	})
	if err != nil {
		return err
	}
	got, isSet := result.GetResult().(*apipb.PreferencesResponse_Result_SetDefaultProfileResult_)
	if !isSet {
		return wrongPreferenceAnswer("SetDefaultProfile", result)
	}
	return checkStatus("Conn.SetDefaultProfile", got.SetDefaultProfileResult.GetStatus())
}

// preferenceRequest sends one request in a PreferencesRequest, which carries a list, and returns its one result.
func (c api) preferenceRequest(ctx context.Context, request *apipb.PreferencesRequest_Request) (*apipb.PreferencesResponse_Result, error) {
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_PreferencesRequest{PreferencesRequest: &apipb.PreferencesRequest{
			Requests: []*apipb.PreferencesRequest_Request{request},
		}},
	})
	if err != nil {
		return nil, err
	}
	results := resp.GetPreferencesResponse().GetResults()
	if len(results) != 1 {
		return nil, &APIError{Message: fmt.Sprintf("Preferences: sent 1 request, iTerm2 answered with %d results", len(results))}
	}
	return results[0], nil
}

func wrongPreferenceAnswer(what string, result *apipb.PreferencesResponse_Result) error {
	if _, unrecognized := result.GetResult().(*apipb.PreferencesResponse_Result_UnrecognizedRequest); unrecognized {
		return &APIError{Message: what + ": iTerm2 did not recognise the request"}
	}
	return &APIError{Message: fmt.Sprintf("%s: iTerm2 answered with a result of another kind (%T)", what, result.GetResult())}
}
