package iterm2_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/taumatix/iterm2-go/apipb"
)

func TestFocusStateReturnsTheNotificationsThatDescribeIt(t *testing.T) {
	rec := newRecorder2(&apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_FocusResponse{
		FocusResponse: &apipb.FocusResponse{Notifications: []*apipb.FocusChangedNotification{
			{Event: &apipb.FocusChangedNotification_ApplicationActive{ApplicationActive: true}},
			{Event: &apipb.FocusChangedNotification_Session{Session: "s-1"}},
		}},
	}})
	conn := connect(t, startFake(t, rec.option()))

	got, err := conn.FocusState(testContext(t))
	require.NoError(t, err)

	require.Len(t, got, 2)
	assert.True(t, got[0].GetApplicationActive())
	assert.Equal(t, "s-1", got[1].GetSession())
	assert.NotNil(t, rec.last(t).GetFocusRequest())
}

func TestFocusStateOfNothingIsEmpty(t *testing.T) {
	rec := newRecorder2(&apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_FocusResponse{FocusResponse: &apipb.FocusResponse{}}})
	conn := connect(t, startFake(t, rec.option()))

	got, err := conn.FocusState(testContext(t))
	require.NoError(t, err)
	assert.Empty(t, got)
}
