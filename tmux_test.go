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

func tmuxReply(status apipb.TmuxResponse_Status, payload func(*apipb.TmuxResponse)) *apipb.ServerOriginatedMessage {
	r := &apipb.TmuxResponse{Status: status.Enum()}
	if payload != nil {
		payload(r)
	}
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_TmuxResponse{TmuxResponse: r}}
}

func TestTmuxConnectionsListsThemWithTheirSessions(t *testing.T) {
	rec := newRecorder2(tmuxReply(apipb.TmuxResponse_OK, func(r *apipb.TmuxResponse) {
		r.Payload = &apipb.TmuxResponse_ListConnections_{ListConnections: &apipb.TmuxResponse_ListConnections{Connections: []*apipb.TmuxResponse_ListConnections_Connection{
			{ConnectionId: proto.String("c-1"), OwningSessionId: proto.String("s-1")},
		}}}
	}))
	conn := connect(t, startFake(t, rec.option()))

	got, err := conn.TmuxConnections(testContext(t))
	require.NoError(t, err)

	assert.Equal(t, []iterm2.TmuxConnection{{ID: "c-1", OwningSessionID: "s-1"}}, got)
	assert.NotNil(t, rec.last(t).GetTmuxRequest().GetListConnections())
}

func TestTmuxCommandReturnsTheOutput(t *testing.T) {
	rec := newRecorder2(tmuxReply(apipb.TmuxResponse_OK, func(r *apipb.TmuxResponse) {
		r.Payload = &apipb.TmuxResponse_SendCommand_{SendCommand: &apipb.TmuxResponse_SendCommand{Output: proto.String("out\n")}}
	}))
	conn := connect(t, startFake(t, rec.option()))

	out, err := conn.TmuxCommand(testContext(t), "c-1", "cmd")
	require.NoError(t, err)

	assert.Equal(t, "out\n", out)
	sc := rec.last(t).GetTmuxRequest().GetSendCommand()
	assert.Equal(t, "c-1", sc.GetConnectionId())
	assert.Equal(t, "cmd", sc.GetCommand())
}

func TestTmuxCommandWithNoOutputFieldIsAnError(t *testing.T) {
	rec := newRecorder2(tmuxReply(apipb.TmuxResponse_OK, func(r *apipb.TmuxResponse) {
		r.Payload = &apipb.TmuxResponse_SendCommand_{SendCommand: &apipb.TmuxResponse_SendCommand{}}
	}))
	conn := connect(t, startFake(t, rec.option()))

	_, err := conn.TmuxCommand(testContext(t), "c-1", "cmd")

	var api *iterm2.APIError
	assert.ErrorAs(t, err, &api, "api.proto: if the output is not set, an error occurred")
}

func TestSetTmuxWindowVisibleSendsTheFlag(t *testing.T) {
	rec := newRecorder2(tmuxReply(apipb.TmuxResponse_OK, nil))
	conn := connect(t, startFake(t, rec.option()))

	require.NoError(t, conn.SetTmuxWindowVisible(testContext(t), "c-1", "w-2", false))

	req := rec.last(t).GetTmuxRequest().GetSetWindowVisible()
	assert.Equal(t, "c-1", req.GetConnectionId())
	assert.Equal(t, "w-2", req.GetWindowId())
	require.NotNil(t, req.Visible)
	assert.False(t, req.GetVisible(), "false is a value to send, not an absent field")
}

func TestCreateTmuxWindowReturnsTheTabID(t *testing.T) {
	rec := newRecorder2(tmuxReply(apipb.TmuxResponse_OK, func(r *apipb.TmuxResponse) {
		r.Payload = &apipb.TmuxResponse_CreateWindow_{CreateWindow: &apipb.TmuxResponse_CreateWindow{TabId: proto.String("t-7")}}
	}))
	conn := connect(t, startFake(t, rec.option()))

	tab, err := conn.CreateTmuxWindow(testContext(t), "c-1", "")
	require.NoError(t, err)

	assert.Equal(t, "t-7", tab)
	cw := rec.last(t).GetTmuxRequest().GetCreateWindow()
	assert.Equal(t, "c-1", cw.GetConnectionId())
	assert.Nil(t, cw.Affinity, "no affinity given: none sent")
}

func TestTmuxCallsReportTheirStatus(t *testing.T) {
	for status, want := range map[apipb.TmuxResponse_Status]string{
		apipb.TmuxResponse_INVALID_REQUEST:       "INVALID_REQUEST",
		apipb.TmuxResponse_INVALID_CONNECTION_ID: "INVALID_CONNECTION_ID",
		apipb.TmuxResponse_INVALID_WINDOW_ID:     "INVALID_WINDOW_ID",
	} {
		rec := newRecorder2(tmuxReply(status, nil))
		conn := connect(t, startFake(t, rec.option()))

		err := conn.SetTmuxWindowVisible(testContext(t), "c", "w", true)

		var se *iterm2.StatusError
		require.True(t, errors.As(err, &se), "got %v", err)
		assert.Equal(t, want, se.Status)
		assert.Equal(t, "Conn.SetTmuxWindowVisible", se.Op)
	}
}

func TestTmuxCallsNeedTheirIdentifiers(t *testing.T) {
	rec := newRecorder2(tmuxReply(apipb.TmuxResponse_OK, nil))
	conn := connect(t, startFake(t, rec.option()))

	_, err := conn.TmuxCommand(testContext(t), "", "cmd")
	assert.Error(t, err)
	_, err = conn.TmuxCommand(testContext(t), "c", "")
	assert.Error(t, err)
	assert.Error(t, conn.SetTmuxWindowVisible(testContext(t), "c", "", true))
	_, err = conn.CreateTmuxWindow(testContext(t), "", "")
	assert.Error(t, err)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Empty(t, rec.requests, "nothing was sent")
}
