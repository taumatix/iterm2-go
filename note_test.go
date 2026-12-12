package iterm2_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
	"github.com/taumatix/iterm2-go/internal/fakeiterm"
)

// noteServer answers ListSessions with one pane and the property calls with the given
// replies, remembering the property requests it saw.
type noteServer struct {
	mu      sync.Mutex
	gets    []*apipb.GetPropertyRequest
	sets    []*apipb.SetPropertyRequest
	getResp *apipb.GetPropertyResponse
	setResp *apipb.SetPropertyResponse
}

func (n *noteServer) option() fakeiterm.Option {
	return fakeiterm.WithHandler(func(req *apipb.ClientOriginatedMessage) *apipb.ServerOriginatedMessage {
		n.mu.Lock()
		defer n.mu.Unlock()
		switch {
		case req.GetListSessionsRequest() != nil:
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ListSessionsResponse{
				ListSessionsResponse: &apipb.ListSessionsResponse{Windows: []*apipb.ListSessionsResponse_Window{{
					WindowId: proto.String("w-1"),
					Tabs: []*apipb.ListSessionsResponse_Tab{{
						TabId: proto.String("t-1"),
						Root:  &apipb.SplitTreeNode{Links: []*apipb.SplitTreeNode_SplitTreeLink{sessionLink("s-1", "one")}},
					}},
				}}},
			}}
		case req.GetGetPropertyRequest() != nil:
			n.gets = append(n.gets, proto.Clone(req.GetGetPropertyRequest()).(*apipb.GetPropertyRequest))
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_GetPropertyResponse{GetPropertyResponse: n.getResp}}
		case req.GetSetPropertyRequest() != nil:
			n.sets = append(n.sets, proto.Clone(req.GetSetPropertyRequest()).(*apipb.SetPropertyRequest))
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_SetPropertyResponse{SetPropertyResponse: n.setResp}}
		}
		return nil
	})
}

func noteSession(t *testing.T, n *noteServer) *iterm2.Session {
	t.Helper()
	conn := connect(t, startFake(t, n.option()))
	h, err := conn.ListSessions(testContext(t))
	require.NoError(t, err)
	s := h.Session("s-1")
	require.NotNil(t, s)
	return s
}

func TestNoteReadsTheSessionNoteProperty(t *testing.T) {
	n := &noteServer{getResp: &apipb.GetPropertyResponse{
		Status:    apipb.GetPropertyResponse_OK.Enum(),
		JsonValue: proto.String(`{"text":"deploy me","visible":true,"collapsed":false}`),
	}}
	s := noteSession(t, n)

	got, err := s.Note(testContext(t))
	require.NoError(t, err)

	assert.Equal(t, iterm2.SessionNote{Text: "deploy me", Visible: true}, got)
	require.Len(t, n.gets, 1)
	assert.Equal(t, "s-1", n.gets[0].GetSessionId())
	assert.Equal(t, "session_note", n.gets[0].GetName())
}

func TestSetNoteSendsOnlyTheFieldsSet(t *testing.T) {
	n := &noteServer{setResp: &apipb.SetPropertyResponse{Status: apipb.SetPropertyResponse_OK.Enum()}}
	s := noteSession(t, n)

	text := "remember the milk"
	visible := false
	require.NoError(t, s.SetNote(testContext(t), iterm2.SessionNoteUpdate{Text: &text, Visible: &visible}))

	require.Len(t, n.sets, 1)
	assert.Equal(t, "s-1", n.sets[0].GetSessionId())
	assert.Equal(t, "session_note", n.sets[0].GetName())
	assert.JSONEq(t, `{"text":"remember the milk","visible":false}`, n.sets[0].GetJsonValue())
}

func TestNoteReportsAStatusFailure(t *testing.T) {
	n := &noteServer{getResp: &apipb.GetPropertyResponse{Status: apipb.GetPropertyResponse_INVALID_TARGET.Enum()}}
	s := noteSession(t, n)

	_, err := s.Note(testContext(t))

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "Session.Note", se.Op)
}

func TestSetNoteReportsAStatusFailure(t *testing.T) {
	n := &noteServer{setResp: &apipb.SetPropertyResponse{Status: apipb.SetPropertyResponse_INVALID_VALUE.Enum()}}
	s := noteSession(t, n)

	err := s.SetNote(testContext(t), iterm2.SessionNoteUpdate{})

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "Session.SetNote", se.Op)
}

func TestNoteRejectsAValueThatIsNotANote(t *testing.T) {
	n := &noteServer{getResp: &apipb.GetPropertyResponse{
		Status:    apipb.GetPropertyResponse_OK.Enum(),
		JsonValue: proto.String(`"nope"`),
	}}
	s := noteSession(t, n)

	_, err := s.Note(testContext(t))

	assert.Error(t, err)
}

// A property name this iTerm2 does not know is an iTerm2 too old for the request, which is what
// ErrNotSupported says. Until now nothing returned it.
func TestNoteOnAnITerm2WithoutThePropertyIsNotSupported(t *testing.T) {
	n := &noteServer{
		getResp: &apipb.GetPropertyResponse{Status: apipb.GetPropertyResponse_UNRECOGNIZED_NAME.Enum()},
		setResp: &apipb.SetPropertyResponse{Status: apipb.SetPropertyResponse_UNRECOGNIZED_NAME.Enum()},
	}
	s := noteSession(t, n)

	_, getErr := s.Note(testContext(t))
	setErr := s.SetNote(testContext(t), iterm2.SessionNoteUpdate{})

	for name, err := range map[string]error{"Note": getErr, "SetNote": setErr} {
		assert.ErrorIs(t, err, iterm2.ErrNotSupported, name)
		var se *iterm2.StatusError
		assert.True(t, errors.As(err, &se), "%s still carries its status", name)
	}
}

func TestOtherStatusFailuresAreNotNotSupported(t *testing.T) {
	n := &noteServer{getResp: &apipb.GetPropertyResponse{Status: apipb.GetPropertyResponse_INVALID_TARGET.Enum()}}
	s := noteSession(t, n)

	_, err := s.Note(testContext(t))

	assert.NotErrorIs(t, err, iterm2.ErrNotSupported)
}
