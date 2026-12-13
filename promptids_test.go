package iterm2_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

func promptListReply(status apipb.ListPromptsResponse_Status, ids ...string) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ListPromptsResponse{
		ListPromptsResponse: &apipb.ListPromptsResponse{Status: status.Enum(), UniquePromptId: ids},
	}}
}

func TestPromptIDsListsThemOldestFirstAsGiven(t *testing.T) {
	rec := newRecorder2(promptListReply(apipb.ListPromptsResponse_OK, "p-1", "p-2", "p-3"))
	conn := connect(t, startFake(t, rec.option()))

	got, err := mustSessions(t, conn).Session("s-1").PromptIDs(testContext(t), "", "")
	require.NoError(t, err)

	assert.Equal(t, []string{"p-1", "p-2", "p-3"}, got)
	req := rec.last(t).GetListPromptsRequest()
	assert.Equal(t, "s-1", req.GetSession())
	assert.Nil(t, req.FirstUniqueId, "unset starts at the oldest")
	assert.Nil(t, req.LastUniqueId, "unset ends at the newest")
}

func TestPromptIDsCanBeBoundedByTwoPromptIDs(t *testing.T) {
	rec := newRecorder2(promptListReply(apipb.ListPromptsResponse_OK, "p-2"))
	conn := connect(t, startFake(t, rec.option()))

	_, err := mustSessions(t, conn).Session("s-1").PromptIDs(testContext(t), "p-2", "p-5")
	require.NoError(t, err)

	req := rec.last(t).GetListPromptsRequest()
	assert.Equal(t, "p-2", req.GetFirstUniqueId())
	assert.Equal(t, "p-5", req.GetLastUniqueId())
}

func TestPromptIDsReportsAStatusFailure(t *testing.T) {
	rec := newRecorder2(promptListReply(apipb.ListPromptsResponse_SESSION_NOT_FOUND))
	conn := connect(t, startFake(t, rec.option()))

	_, err := mustSessions(t, conn).Session("s-1").PromptIDs(testContext(t), "", "")

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "Session.PromptIDs", se.Op)
}
