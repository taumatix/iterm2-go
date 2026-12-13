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

type promptServer struct {
	mu   sync.Mutex
	reqs []*apipb.GetPromptRequest
	resp *apipb.GetPromptResponse
}

func (p *promptServer) option() fakeiterm.Option {
	return fakeiterm.WithHandler(func(req *apipb.ClientOriginatedMessage) *apipb.ServerOriginatedMessage {
		p.mu.Lock()
		defer p.mu.Unlock()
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
		case req.GetGetPromptRequest() != nil:
			p.reqs = append(p.reqs, proto.Clone(req.GetGetPromptRequest()).(*apipb.GetPromptRequest))
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_GetPromptResponse{GetPromptResponse: p.resp}}
		}
		return nil
	})
}

func promptSession(t *testing.T, p *promptServer) *iterm2.Session {
	t.Helper()
	conn := connect(t, startFake(t, p.option()))
	h, err := conn.ListSessions(testContext(t))
	require.NoError(t, err)
	s := h.Session("s-1")
	require.NotNil(t, s)
	return s
}

func TestPromptReadsTheLastPromptOfASession(t *testing.T) {
	p := &promptServer{resp: &apipb.GetPromptResponse{
		Status:           apipb.GetPromptResponse_OK.Enum(),
		Command:          proto.String("make test"),
		WorkingDirectory: proto.String("/srv/app"),
		PromptState:      apipb.GetPromptResponse_FINISHED.Enum(),
		ExitStatus:       proto.Uint32(2),
		UniquePromptId:   proto.String("pr-9"),
	}}
	s := promptSession(t, p)

	got, err := s.Prompt(testContext(t), "")
	require.NoError(t, err)

	assert.Equal(t, "make test", got.Command)
	assert.Equal(t, "/srv/app", got.WorkingDirectory)
	assert.Equal(t, iterm2.PromptFinished, got.State)
	require.NotNil(t, got.ExitStatus)
	assert.Equal(t, uint32(2), *got.ExitStatus)
	assert.Equal(t, "pr-9", got.ID)
	require.Len(t, p.reqs, 1)
	assert.Equal(t, "s-1", p.reqs[0].GetSession())
	assert.Nil(t, p.reqs[0].UniquePromptId, "no id asked for: the last prompt")
}

func TestPromptAsksForANamedPromptWhenGivenItsID(t *testing.T) {
	p := &promptServer{resp: &apipb.GetPromptResponse{Status: apipb.GetPromptResponse_OK.Enum(), PromptState: apipb.GetPromptResponse_RUNNING.Enum()}}
	s := promptSession(t, p)

	got, err := s.Prompt(testContext(t), "pr-3")
	require.NoError(t, err)

	assert.Equal(t, "pr-3", p.reqs[0].GetUniquePromptId())
	assert.Equal(t, iterm2.PromptRunning, got.State)
	assert.Nil(t, got.ExitStatus, "no exit status until the command finishes")
}

func TestPromptReportsAnUnavailablePrompt(t *testing.T) {
	p := &promptServer{resp: &apipb.GetPromptResponse{Status: apipb.GetPromptResponse_PROMPT_UNAVAILABLE.Enum()}}
	s := promptSession(t, p)

	_, err := s.Prompt(testContext(t), "")

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "PROMPT_UNAVAILABLE", se.Status)
	assert.Equal(t, "Session.Prompt", se.Op)
}
