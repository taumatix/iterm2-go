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

// bufferServer answers ListSessions with one pane and GetBuffer with the given response,
// remembering the requests.
type bufferServer struct {
	mu   sync.Mutex
	reqs []*apipb.GetBufferRequest
	resp *apipb.GetBufferResponse
}

func (b *bufferServer) option() fakeiterm.Option {
	return fakeiterm.WithHandler(func(req *apipb.ClientOriginatedMessage) *apipb.ServerOriginatedMessage {
		b.mu.Lock()
		defer b.mu.Unlock()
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
		case req.GetGetBufferRequest() != nil:
			b.reqs = append(b.reqs, proto.Clone(req.GetGetBufferRequest()).(*apipb.GetBufferRequest))
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_GetBufferResponse{GetBufferResponse: b.resp}}
		}
		return nil
	})
}

func bufferSession(t *testing.T, b *bufferServer) *iterm2.Session {
	t.Helper()
	conn := connect(t, startFake(t, b.option()))
	h, err := conn.ListSessions(testContext(t))
	require.NoError(t, err)
	s := h.Session("s-1")
	require.NotNil(t, s)
	return s
}

func lines(texts ...string) []*apipb.LineContents {
	out := make([]*apipb.LineContents, len(texts))
	for i, text := range texts {
		out[i] = &apipb.LineContents{Text: proto.String(text)}
	}
	return out
}

func TestScreenTextReturnsTheVisibleLines(t *testing.T) {
	b := &bufferServer{resp: &apipb.GetBufferResponse{Status: apipb.GetBufferResponse_OK.Enum(), Contents: lines("$ ls", "a b", "")}}
	s := bufferSession(t, b)

	got, err := s.ScreenText(testContext(t))
	require.NoError(t, err)

	assert.Equal(t, []string{"$ ls", "a b", ""}, got)
	require.Len(t, b.reqs, 1)
	assert.Equal(t, "s-1", b.reqs[0].GetSession())
	assert.True(t, b.reqs[0].GetLineRange().GetScreenContentsOnly())
}

func TestTrailingTextAsksForTheLastLinesIncludingScrollback(t *testing.T) {
	b := &bufferServer{resp: &apipb.GetBufferResponse{Status: apipb.GetBufferResponse_OK.Enum(), Contents: lines("x", "y")}}
	s := bufferSession(t, b)

	got, err := s.TrailingText(testContext(t), 50)
	require.NoError(t, err)

	assert.Equal(t, []string{"x", "y"}, got)
	require.Len(t, b.reqs, 1)
	assert.Equal(t, int32(50), b.reqs[0].GetLineRange().GetTrailingLines())
	assert.False(t, b.reqs[0].GetLineRange().GetScreenContentsOnly())
}

func TestTrailingTextRefusesANonPositiveCount(t *testing.T) {
	b := &bufferServer{resp: &apipb.GetBufferResponse{Status: apipb.GetBufferResponse_OK.Enum()}}
	s := bufferSession(t, b)

	_, err := s.TrailingText(testContext(t), 0)

	assert.Error(t, err)
	assert.Empty(t, b.reqs, "nothing was sent")
}

func TestScreenTextReportsAStatusFailure(t *testing.T) {
	b := &bufferServer{resp: &apipb.GetBufferResponse{Status: apipb.GetBufferResponse_SESSION_NOT_FOUND.Enum()}}
	s := bufferSession(t, b)

	_, err := s.ScreenText(testContext(t))

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "Session.ScreenText", se.Op)
}
