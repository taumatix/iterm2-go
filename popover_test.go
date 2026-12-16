package iterm2_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

func statusBarReply(status apipb.StatusBarComponentResponse_Status) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_StatusBarComponentResponse{
		StatusBarComponentResponse: &apipb.StatusBarComponentResponse{Status: status.Enum()},
	}}
}

func TestOpenStatusBarPopoverSendsTheHTMLAndSize(t *testing.T) {
	rec := newRecorder2(statusBarReply(apipb.StatusBarComponentResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	err := mustSessions(t, conn).Session("s-1").OpenStatusBarPopover(testContext(t), "com.example.git-branch", "<b>hi</b>", 300, 120)
	require.NoError(t, err)

	req := rec.last(t).GetStatusBarComponentRequest()
	assert.Equal(t, "com.example.git-branch", req.GetIdentifier())
	pop := req.GetOpenPopover()
	assert.Equal(t, "s-1", pop.GetSessionId())
	assert.Equal(t, "<b>hi</b>", pop.GetHtml())
	assert.Equal(t, int32(300), pop.GetSize().GetWidth())
	assert.Equal(t, int32(120), pop.GetSize().GetHeight())
}

func TestOpenStatusBarPopoverReportsItsStatus(t *testing.T) {
	rec := newRecorder2(statusBarReply(apipb.StatusBarComponentResponse_INVALID_IDENTIFIER))
	conn := connect(t, startFake(t, rec.option()))

	err := mustSessions(t, conn).Session("s-1").OpenStatusBarPopover(testContext(t), "nope", "<p/>", 10, 10)

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "INVALID_IDENTIFIER", se.Status)
	assert.Equal(t, "Session.OpenStatusBarPopover", se.Op)
}

// A component that is not on screen is answered with NOT_VISIBLE, a status api.proto gained on
// 2026-12-16; the error names it rather than printing its number.
func TestOpenStatusBarPopoverNamesNotVisible(t *testing.T) {
	rec := newRecorder2(statusBarReply(apipb.StatusBarComponentResponse_NOT_VISIBLE))
	conn := connect(t, startFake(t, rec.option()))

	err := mustSessions(t, conn).Session("s-1").OpenStatusBarPopover(testContext(t), "id", "<p/>", 10, 10)

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "NOT_VISIBLE", se.Status)
	assert.Equal(t, int32(4), se.Code)
}

func TestOpenStatusBarPopoverNeedsAnIdentifierHTMLAndASize(t *testing.T) {
	rec := newRecorder2(statusBarReply(apipb.StatusBarComponentResponse_OK))
	conn := connect(t, startFake(t, rec.option()))
	s := mustSessions(t, conn).Session("s-1")

	assert.Error(t, s.OpenStatusBarPopover(testContext(t), "", "<p/>", 10, 10))
	assert.Error(t, s.OpenStatusBarPopover(testContext(t), "id", "", 10, 10))
	assert.Error(t, s.OpenStatusBarPopover(testContext(t), "id", "<p/>", 0, 10))
	assert.Error(t, s.OpenStatusBarPopover(testContext(t), "id", "<p/>", 10, -1))
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Empty(t, rec.requests, "nothing was sent")
}
