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

func selectionGetReply(sel *apipb.Selection) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_SelectionResponse{
		SelectionResponse: &apipb.SelectionResponse{
			Status: apipb.SelectionResponse_OK.Enum(),
			Response: &apipb.SelectionResponse_GetSelectionResponse_{GetSelectionResponse: &apipb.SelectionResponse_GetSelectionResponse{
				Selection: sel,
			}},
		},
	}}
}

func selectionStatusReply(status apipb.SelectionResponse_Status) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_SelectionResponse{
		SelectionResponse: &apipb.SelectionResponse{Status: status.Enum()},
	}}
}

func protoSub(x1 int32, y1 int64, x2 int32, y2 int64, mode apipb.SelectionMode, connected bool) *apipb.SubSelection {
	return &apipb.SubSelection{
		WindowedCoordRange: &apipb.WindowedCoordRange{CoordRange: &apipb.CoordRange{
			Start: &apipb.Coord{X: proto.Int32(x1), Y: proto.Int64(y1)},
			End:   &apipb.Coord{X: proto.Int32(x2), Y: proto.Int64(y2)},
		}},
		SelectionMode: mode.Enum(),
		Connected:     proto.Bool(connected),
	}
}

func TestSelectionReadsEachSubSelection(t *testing.T) {
	boxed := protoSub(2, 5, 9, 7, apipb.SelectionMode_BOX, true)
	boxed.WindowedCoordRange.Columns = &apipb.Range{Location: proto.Int64(2), Length: proto.Int64(8)}
	rec := newRecorder2(selectionGetReply(&apipb.Selection{SubSelections: []*apipb.SubSelection{
		protoSub(0, 1, 4, 1, apipb.SelectionMode_WORD, false), boxed,
	}}))
	conn := connect(t, startFake(t, rec.option()))

	got, err := mustSessions(t, conn).Session("s-1").Selection(testContext(t))
	require.NoError(t, err)

	require.Len(t, got, 2)
	assert.Equal(t, iterm2.SubSelection{
		Range: iterm2.CellRange{Start: iterm2.Coord{X: 0, Y: 1}, End: iterm2.Coord{X: 4, Y: 1}}, Mode: iterm2.SelectionWord,
	}, got[0])
	assert.Equal(t, iterm2.SelectionBox, got[1].Mode)
	assert.True(t, got[1].Connected)
	require.NotNil(t, got[1].Columns)
	assert.Equal(t, iterm2.ColumnRange{Location: 2, Length: 8}, *got[1].Columns)
	assert.Equal(t, "s-1", rec.last(t).GetSelectionRequest().GetGetSelectionRequest().GetSessionId())
}

func TestSetSelectionSendsEachSubSelection(t *testing.T) {
	rec := newRecorder2(selectionStatusReply(apipb.SelectionResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	err := mustSessions(t, conn).Session("s-1").SetSelection(testContext(t), iterm2.Selection{
		{Range: iterm2.CellRange{Start: iterm2.Coord{X: 1, Y: 2}, End: iterm2.Coord{X: 8, Y: 3}}, Mode: iterm2.SelectionLine, Connected: true},
	})
	require.NoError(t, err)

	req := rec.last(t).GetSelectionRequest().GetSetSelectionRequest()
	assert.Equal(t, "s-1", req.GetSessionId())
	subs := req.GetSelection().GetSubSelections()
	require.Len(t, subs, 1)
	r := subs[0].GetWindowedCoordRange().GetCoordRange()
	assert.Equal(t, int32(1), r.GetStart().GetX())
	assert.Equal(t, int64(3), r.GetEnd().GetY())
	assert.Equal(t, apipb.SelectionMode_LINE, subs[0].GetSelectionMode())
	assert.True(t, subs[0].GetConnected())
	assert.Nil(t, subs[0].GetWindowedCoordRange().Columns, "no columns given: none sent")
}

func TestSelectionReportsItsRefusals(t *testing.T) {
	for status, want := range map[apipb.SelectionResponse_Status]string{
		apipb.SelectionResponse_INVALID_SESSION: "INVALID_SESSION",
		apipb.SelectionResponse_INVALID_RANGE:   "INVALID_RANGE",
	} {
		rec := newRecorder2(selectionStatusReply(status))
		conn := connect(t, startFake(t, rec.option()))
		s := mustSessions(t, conn).Session("s-1")

		_, getErr := s.Selection(testContext(t))
		setErr := s.SetSelection(testContext(t), iterm2.Selection{{}})

		for op, err := range map[string]error{"Session.Selection": getErr, "Session.SetSelection": setErr} {
			var se *iterm2.StatusError
			require.True(t, errors.As(err, &se), "%s: got %v", op, err)
			assert.Equal(t, want, se.Status)
			assert.Equal(t, op, se.Op)
		}
	}
}
