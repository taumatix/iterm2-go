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

// replyRecorder answers ListSessions with one pane, s-1, and every other request with reply, recording those.
type replyRecorder struct {
	mu       sync.Mutex
	requests []*apipb.ClientOriginatedMessage
	reply    *apipb.ServerOriginatedMessage
}

func newRecorder2(reply *apipb.ServerOriginatedMessage) *replyRecorder {
	return &replyRecorder{reply: reply}
}

func (r *replyRecorder) option() fakeiterm.Option {
	return fakeiterm.WithHandler(func(req *apipb.ClientOriginatedMessage) *apipb.ServerOriginatedMessage {
		if req.GetListSessionsRequest() != nil {
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ListSessionsResponse{
				ListSessionsResponse: &apipb.ListSessionsResponse{Windows: []*apipb.ListSessionsResponse_Window{{
					WindowId: proto.String("w-1"),
					Tabs: []*apipb.ListSessionsResponse_Tab{{
						TabId: proto.String("t-1"),
						Root:  &apipb.SplitTreeNode{Links: []*apipb.SplitTreeNode_SplitTreeLink{sessionLink("s-1", "one")}},
					}},
				}}},
			}}
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		r.requests = append(r.requests, proto.Clone(req).(*apipb.ClientOriginatedMessage))
		return proto.Clone(r.reply).(*apipb.ServerOriginatedMessage)
	})
}

func (r *replyRecorder) last(t *testing.T) *apipb.ClientOriginatedMessage {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	require.NotEmpty(t, r.requests)
	return r.requests[len(r.requests)-1]
}

func mustSessions(t *testing.T, conn *iterm2.Conn) *iterm2.Hierarchy {
	t.Helper()
	h, err := conn.ListSessions(testContext(t))
	require.NoError(t, err)
	return h
}

func restartReply(status apipb.RestartSessionResponse_Status) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_RestartSessionResponse{
		RestartSessionResponse: &apipb.RestartSessionResponse{Status: status.Enum()},
	}}
}

func injectReply(statuses ...apipb.InjectResponse_Status) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_InjectResponse{
		InjectResponse: &apipb.InjectResponse{Status: statuses},
	}}
}

func TestRestartAsksForARestartOfTheSession(t *testing.T) {
	rec := newRecorder2(restartReply(apipb.RestartSessionResponse_OK))
	conn := connect(t, startFake(t, rec.option()))
	h := mustSessions(t, conn)

	require.NoError(t, h.Session("s-1").Restart(testContext(t), false))
	req := rec.last(t).GetRestartSessionRequest()
	assert.Equal(t, "s-1", req.GetSessionId())
	assert.False(t, req.GetOnlyIfExited())

	require.NoError(t, h.Session("s-1").Restart(testContext(t), true))
	assert.True(t, rec.last(t).GetRestartSessionRequest().GetOnlyIfExited())
}

func TestRestartReportsASessionThatCannotBeRestarted(t *testing.T) {
	rec := newRecorder2(restartReply(apipb.RestartSessionResponse_SESSION_NOT_RESTARTABLE))
	conn := connect(t, startFake(t, rec.option()))

	err := mustSessions(t, conn).Session("s-1").Restart(testContext(t), true)

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "SESSION_NOT_RESTARTABLE", se.Status)
	assert.Equal(t, "Session.Restart", se.Op)
}

func TestInjectSendsBytesToEachSession(t *testing.T) {
	rec := newRecorder2(injectReply(apipb.InjectResponse_OK, apipb.InjectResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	require.NoError(t, conn.Inject(testContext(t), []byte("\x1b[31mred\x1b[0m"), "s-1", "s-2"))

	req := rec.last(t).GetInjectRequest()
	assert.Equal(t, []string{"s-1", "s-2"}, req.GetSessionId())
	assert.Equal(t, []byte("\x1b[31mred\x1b[0m"), req.GetData())
}

func TestInjectNamesTheSessionsItCouldNotFind(t *testing.T) {
	rec := newRecorder2(injectReply(apipb.InjectResponse_OK, apipb.InjectResponse_SESSION_NOT_FOUND))
	conn := connect(t, startFake(t, rec.option()))

	err := conn.Inject(testContext(t), []byte("x"), "s-1", "gone")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "gone")
	assert.NotContains(t, err.Error(), "s-1")
	var se *iterm2.StatusError
	assert.True(t, errors.As(err, &se))
	assert.Equal(t, "SESSION_NOT_FOUND", se.Status)
}

func TestInjectNeedsASessionAndSomethingToSend(t *testing.T) {
	rec := newRecorder2(injectReply())
	conn := connect(t, startFake(t, rec.option()))

	assert.Error(t, conn.Inject(testContext(t), []byte("x")))
	assert.Error(t, conn.Inject(testContext(t), nil, "s-1"))
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Empty(t, rec.requests, "nothing was sent")
}

func TestInjectRefusesAShortAnswer(t *testing.T) {
	rec := newRecorder2(injectReply(apipb.InjectResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	err := conn.Inject(testContext(t), []byte("x"), "s-1", "s-2")

	assert.Error(t, err, "one status for two sessions: iTerm2 and this package disagree")
}
