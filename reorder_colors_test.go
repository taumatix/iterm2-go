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

func reorderReply(status apipb.ReorderTabsResponse_Status) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ReorderTabsResponse{
		ReorderTabsResponse: &apipb.ReorderTabsResponse{Status: status.Enum()},
	}}
}

func TestReorderTabsSendsEachWindowsOrder(t *testing.T) {
	rec := newRecorder2(reorderReply(apipb.ReorderTabsResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	err := conn.ReorderTabs(testContext(t),
		iterm2.TabOrder{WindowID: "w-1", TabIDs: []string{"t-2", "t-1"}},
		iterm2.TabOrder{WindowID: "w-2", TabIDs: []string{"t-9"}})
	require.NoError(t, err)

	got := rec.last(t).GetReorderTabsRequest().GetAssignments()
	require.Len(t, got, 2)
	assert.Equal(t, "w-1", got[0].GetWindowId())
	assert.Equal(t, []string{"t-2", "t-1"}, got[0].GetTabIds())
	assert.Equal(t, "w-2", got[1].GetWindowId())
}

func TestReorderTabsReportsAnInvalidAssignment(t *testing.T) {
	rec := newRecorder2(reorderReply(apipb.ReorderTabsResponse_INVALID_ASSIGNMENT))
	conn := connect(t, startFake(t, rec.option()))

	err := conn.ReorderTabs(testContext(t), iterm2.TabOrder{WindowID: "w-1", TabIDs: []string{"t-1", "t-1"}})

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "INVALID_ASSIGNMENT", se.Status)
	assert.Equal(t, "Conn.ReorderTabs", se.Op)
}

func TestReorderTabsNeedsAWindowAndSomethingToOrder(t *testing.T) {
	rec := newRecorder2(reorderReply(apipb.ReorderTabsResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	assert.Error(t, conn.ReorderTabs(testContext(t)))
	assert.Error(t, conn.ReorderTabs(testContext(t), iterm2.TabOrder{TabIDs: []string{"t-1"}}))
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Empty(t, rec.requests, "nothing was sent")
}

func presetListReply(names ...string) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ColorPresetResponse{
		ColorPresetResponse: &apipb.ColorPresetResponse{
			Status:   apipb.ColorPresetResponse_OK.Enum(),
			Response: &apipb.ColorPresetResponse_ListPresets_{ListPresets: &apipb.ColorPresetResponse_ListPresets{Name: names}},
		},
	}}
}

func TestColorPresetsListsTheNames(t *testing.T) {
	rec := newRecorder2(presetListReply("Solarized Dark", "Tango Light"))
	conn := connect(t, startFake(t, rec.option()))

	got, err := conn.ColorPresets(testContext(t))
	require.NoError(t, err)

	assert.Equal(t, []string{"Solarized Dark", "Tango Light"}, got)
	assert.NotNil(t, rec.last(t).GetColorPresetRequest().GetListPresets())
}

func TestColorPresetReturnsItsColorSettings(t *testing.T) {
	reply := &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ColorPresetResponse{
		ColorPresetResponse: &apipb.ColorPresetResponse{
			Status: apipb.ColorPresetResponse_OK.Enum(),
			Response: &apipb.ColorPresetResponse_GetPreset_{GetPreset: &apipb.ColorPresetResponse_GetPreset{
				ColorSettings: []*apipb.ColorPresetResponse_GetPreset_ColorSetting{
					{Key: proto.String("key-a"), Red: proto.Float32(0), Green: proto.Float32(0.1), Blue: proto.Float32(0.2), Alpha: proto.Float32(1), ColorSpace: proto.String("sRGB")},
				},
			}},
		},
	}}
	rec := newRecorder2(reply)
	conn := connect(t, startFake(t, rec.option()))

	got, err := conn.ColorPreset(testContext(t), "Solarized Dark")
	require.NoError(t, err)

	require.Len(t, got, 1)
	assert.Equal(t, iterm2.ColorSetting{Key: "key-a", Red: 0, Green: 0.1, Blue: 0.2, Alpha: 1, ColorSpace: "sRGB"}, got[0])
	assert.Equal(t, "Solarized Dark", rec.last(t).GetColorPresetRequest().GetGetPreset().GetName())
}

func TestColorPresetReportsAMissingPresetAndNeedsAName(t *testing.T) {
	rec := newRecorder2(&apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ColorPresetResponse{
		ColorPresetResponse: &apipb.ColorPresetResponse{Status: apipb.ColorPresetResponse_PRESET_NOT_FOUND.Enum()},
	}})
	conn := connect(t, startFake(t, rec.option()))

	_, err := conn.ColorPreset(testContext(t), "nope")
	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "PRESET_NOT_FOUND", se.Status)
	assert.Equal(t, "Conn.ColorPreset", se.Op)

	_, err = conn.ColorPreset(testContext(t), "")
	assert.Error(t, err)
}
