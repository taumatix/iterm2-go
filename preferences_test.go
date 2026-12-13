package iterm2_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

type prefResult = apipb.PreferencesResponse_Result

func prefReply(results ...*prefResult) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_PreferencesResponse{
		PreferencesResponse: &apipb.PreferencesResponse{Results: results},
	}}
}

func getPrefResult(json *string) *prefResult {
	r := &apipb.PreferencesResponse_Result_GetPreferenceResult{}
	if json != nil {
		r.JsonValue = proto.String(*json)
	}
	return &prefResult{Result: &apipb.PreferencesResponse_Result_GetPreferenceResult_{GetPreferenceResult: r}}
}

func setPrefResult(s apipb.PreferencesResponse_Result_SetPreferenceResult_Status) *prefResult {
	return &prefResult{Result: &apipb.PreferencesResponse_Result_SetPreferenceResult_{
		SetPreferenceResult: &apipb.PreferencesResponse_Result_SetPreferenceResult{Status: s.Enum()},
	}}
}

func TestPreferenceReadsAValueAndSaysWhetherItWasSet(t *testing.T) {
	v := `42`
	rec := newRecorder2(prefReply(getPrefResult(&v)))
	conn := connect(t, startFake(t, rec.option()))

	got, ok, err := conn.Preference(testContext(t), "k")
	require.NoError(t, err)

	assert.True(t, ok)
	assert.JSONEq(t, `42`, string(got))
	reqs := rec.last(t).GetPreferencesRequest().GetRequests()
	require.Len(t, reqs, 1)
	assert.Equal(t, "k", reqs[0].GetGetPreferenceRequest().GetKey())

	rec2 := newRecorder2(prefReply(getPrefResult(nil)))
	conn2 := connect(t, startFake(t, rec2.option()))
	_, ok, err = conn2.Preference(testContext(t), "unset")
	require.NoError(t, err)
	assert.False(t, ok, "no value assigned")
}

func TestSetPreferenceEncodesTheValueAsJSON(t *testing.T) {
	rec := newRecorder2(prefReply(setPrefResult(apipb.PreferencesResponse_Result_SetPreferenceResult_OK)))
	conn := connect(t, startFake(t, rec.option()))

	require.NoError(t, conn.SetPreference(testContext(t), "k", map[string]any{"a": 1}))

	set := rec.last(t).GetPreferencesRequest().GetRequests()[0].GetSetPreferenceRequest()
	assert.Equal(t, "k", set.GetKey())
	assert.JSONEq(t, `{"a":1}`, set.GetJsonValue())
}

func TestSetPreferenceReportsAValueIterm2Refuses(t *testing.T) {
	rec := newRecorder2(prefReply(setPrefResult(apipb.PreferencesResponse_Result_SetPreferenceResult_INVALID_VALUE)))
	conn := connect(t, startFake(t, rec.option()))

	err := conn.SetPreference(testContext(t), "k", "v")

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "INVALID_VALUE", se.Status)
	assert.Equal(t, "Conn.SetPreference", se.Op)
}

func TestSetPreferenceRefusesAValueThatIsNotJSONBeforeSending(t *testing.T) {
	rec := newRecorder2(prefReply(setPrefResult(apipb.PreferencesResponse_Result_SetPreferenceResult_OK)))
	conn := connect(t, startFake(t, rec.option()))

	assert.Error(t, conn.SetPreference(testContext(t), "k", make(chan int)))
	assert.Error(t, conn.SetPreference(testContext(t), "", "v"))
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Empty(t, rec.requests, "nothing was sent")
}

func TestDefaultProfileReadsAndSetsTheGUID(t *testing.T) {
	get := &prefResult{Result: &apipb.PreferencesResponse_Result_GetDefaultProfileResult_{
		GetDefaultProfileResult: &apipb.PreferencesResponse_Result_GetDefaultProfileResult{Guid: proto.String("g-1")},
	}}
	rec := newRecorder2(prefReply(get))
	conn := connect(t, startFake(t, rec.option()))

	guid, err := conn.DefaultProfile(testContext(t))
	require.NoError(t, err)
	assert.Equal(t, "g-1", guid)
	assert.NotNil(t, rec.last(t).GetPreferencesRequest().GetRequests()[0].GetGetDefaultProfileRequest())

	bad := &prefResult{Result: &apipb.PreferencesResponse_Result_SetDefaultProfileResult_{
		SetDefaultProfileResult: &apipb.PreferencesResponse_Result_SetDefaultProfileResult{Status: apipb.PreferencesResponse_Result_SetDefaultProfileResult_BAD_GUID.Enum()},
	}}
	rec2 := newRecorder2(prefReply(bad))
	conn2 := connect(t, startFake(t, rec2.option()))
	err = conn2.SetDefaultProfile(testContext(t), "nope")
	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "BAD_GUID", se.Status)
	assert.Equal(t, "nope", rec2.last(t).GetPreferencesRequest().GetRequests()[0].GetSetDefaultProfileRequest().GetGuid())
}

func TestAPreferencesAnswerOfTheWrongShapeIsRefused(t *testing.T) {
	unrecognized := &prefResult{Result: &apipb.PreferencesResponse_Result_UnrecognizedRequest{UnrecognizedRequest: &apipb.PreferencesResponse_Result_UnrecognizedResult{}}}
	for name, reply := range map[string]*apipb.ServerOriginatedMessage{
		"no results":   prefReply(),
		"unrecognized": prefReply(unrecognized),
		"wrong result": prefReply(setPrefResult(apipb.PreferencesResponse_Result_SetPreferenceResult_OK)),
	} {
		rec := newRecorder2(reply)
		conn := connect(t, startFake(t, rec.option()))

		_, _, err := conn.Preference(testContext(t), "k")

		var api *iterm2.APIError
		assert.ErrorAs(t, err, &api, name)
	}
}
