package iterm2_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

func arrangementReply(status apipb.SavedArrangementResponse_Status, names ...string) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_SavedArrangementResponse{
		SavedArrangementResponse: &apipb.SavedArrangementResponse{Status: status.Enum(), Names: names},
	}}
}

func TestArrangementsListsTheSavedNames(t *testing.T) {
	rec := newRecorder(arrangementReply(apipb.SavedArrangementResponse_OK, "work", "home"))
	conn := connect(t, startFake(t, rec.option()))

	got, err := conn.Arrangements(testContext(t))
	require.NoError(t, err)

	assert.Equal(t, []string{"work", "home"}, got)
	req := rec.last(t).GetSavedArrangementRequest()
	assert.Equal(t, apipb.SavedArrangementRequest_LIST, req.GetAction())
	assert.Empty(t, req.GetName())
}

func TestSaveArrangementSavesEveryWindowOrOne(t *testing.T) {
	rec := newRecorder(arrangementReply(apipb.SavedArrangementResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	require.NoError(t, conn.SaveArrangement(testContext(t), "work", ""))
	req := rec.last(t).GetSavedArrangementRequest()
	assert.Equal(t, apipb.SavedArrangementRequest_SAVE, req.GetAction())
	assert.Equal(t, "work", req.GetName())
	assert.Nil(t, req.WindowId, "no window: every window is saved")

	require.NoError(t, conn.SaveArrangement(testContext(t), "work", "w-1"))
	assert.Equal(t, "w-1", rec.last(t).GetSavedArrangementRequest().GetWindowId())
}

func TestRestoreArrangementRestoresAsWindowsOrAsTabsInOne(t *testing.T) {
	rec := newRecorder(arrangementReply(apipb.SavedArrangementResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	require.NoError(t, conn.RestoreArrangement(testContext(t), "work", "w-2"))

	req := rec.last(t).GetSavedArrangementRequest()
	assert.Equal(t, apipb.SavedArrangementRequest_RESTORE, req.GetAction())
	assert.Equal(t, "work", req.GetName())
	assert.Equal(t, "w-2", req.GetWindowId())
}

func TestArrangementCallsReportTheirStatus(t *testing.T) {
	rec := newRecorder(arrangementReply(apipb.SavedArrangementResponse_ARRANGEMENT_NOT_FOUND))
	conn := connect(t, startFake(t, rec.option()))

	err := conn.RestoreArrangement(testContext(t), "missing", "")

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "Conn.RestoreArrangement", se.Op)
	assert.Equal(t, "ARRANGEMENT_NOT_FOUND", se.Status)
}

func TestArrangementsNeedAName(t *testing.T) {
	rec := newRecorder(arrangementReply(apipb.SavedArrangementResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	assert.Error(t, conn.SaveArrangement(testContext(t), "", ""))
	assert.Error(t, conn.RestoreArrangement(testContext(t), "", ""))
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Empty(t, rec.requests, "nothing was sent")
}
