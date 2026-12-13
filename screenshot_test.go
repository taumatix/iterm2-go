package iterm2_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

func screenshotReply(status apipb.ScreenshotResponse_Status, png []byte) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ScreenshotResponse{
		ScreenshotResponse: &apipb.ScreenshotResponse{Status: status.Enum(), Png: png},
	}}
}

func TestScreenshotReturnsThePNGBytes(t *testing.T) {
	png := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3}
	rec := newRecorder2(screenshotReply(apipb.ScreenshotResponse_OK, png))
	conn := connect(t, startFake(t, rec.option()))

	got, err := mustSessions(t, conn).Session("s-1").Screenshot(testContext(t))
	require.NoError(t, err)

	assert.Equal(t, png, got)
	assert.Equal(t, "s-1", rec.last(t).GetScreenshotRequest().GetSession())
}

func TestScreenshotReportsAFailureWithItsStatus(t *testing.T) {
	rec := newRecorder2(screenshotReply(apipb.ScreenshotResponse_INTERNAL_ERROR, nil))
	conn := connect(t, startFake(t, rec.option()))

	_, err := mustSessions(t, conn).Session("s-1").Screenshot(testContext(t))

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "INTERNAL_ERROR", se.Status)
	assert.Equal(t, "Session.Screenshot", se.Op)
}

func TestScreenshotRefusesAnOKAnswerWithNoImage(t *testing.T) {
	rec := newRecorder2(screenshotReply(apipb.ScreenshotResponse_OK, nil))
	conn := connect(t, startFake(t, rec.option()))

	_, err := mustSessions(t, conn).Session("s-1").Screenshot(testContext(t))

	assert.Error(t, err, "api.proto says the png is set when the status is OK")
}
