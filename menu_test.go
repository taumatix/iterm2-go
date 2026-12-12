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

func menuReply(status apipb.MenuItemResponse_Status, checked, enabled bool) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_MenuItemResponse{
		MenuItemResponse: &apipb.MenuItemResponse{Status: status.Enum(), Checked: proto.Bool(checked), Enabled: proto.Bool(enabled)},
	}}
}

func TestSelectMenuItemInvokesIt(t *testing.T) {
	rec := newRecorder(menuReply(apipb.MenuItemResponse_OK, false, true))
	conn := connect(t, startFake(t, rec.option()))

	require.NoError(t, conn.SelectMenuItem(testContext(t), "Shell/New Window"))

	req := rec.last(t).GetMenuItemRequest()
	assert.Equal(t, "Shell/New Window", req.GetIdentifier())
	assert.False(t, req.GetQueryOnly(), "this one runs the item")
}

func TestMenuItemStateOnlyAsksAndNeverInvokes(t *testing.T) {
	rec := newRecorder(menuReply(apipb.MenuItemResponse_OK, true, false))
	conn := connect(t, startFake(t, rec.option()))

	got, err := conn.MenuItemState(testContext(t), "View/Show Tab Bar")
	require.NoError(t, err)

	assert.Equal(t, iterm2.MenuItemState{Checked: true, Enabled: false}, got)
	req := rec.last(t).GetMenuItemRequest()
	assert.True(t, req.GetQueryOnly())
	assert.Equal(t, "View/Show Tab Bar", req.GetIdentifier())
}

func TestSelectMenuItemReportsADisabledOrUnknownItem(t *testing.T) {
	for status, want := range map[apipb.MenuItemResponse_Status]string{
		apipb.MenuItemResponse_DISABLED:       "DISABLED",
		apipb.MenuItemResponse_BAD_IDENTIFIER: "BAD_IDENTIFIER",
	} {
		rec := newRecorder(menuReply(status, false, false))
		conn := connect(t, startFake(t, rec.option()))

		err := conn.SelectMenuItem(testContext(t), "x")

		var se *iterm2.StatusError
		require.True(t, errors.As(err, &se), "got %v", err)
		assert.Equal(t, want, se.Status)
		assert.Equal(t, "Conn.SelectMenuItem", se.Op)
	}
}

func TestMenuItemsNeedAnIdentifier(t *testing.T) {
	rec := newRecorder(menuReply(apipb.MenuItemResponse_OK, false, true))
	conn := connect(t, startFake(t, rec.option()))

	assert.Error(t, conn.SelectMenuItem(testContext(t), ""))
	_, err := conn.MenuItemState(testContext(t), "")
	assert.Error(t, err)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Empty(t, rec.requests, "nothing was sent")
}
