package iterm2

import (
	"context"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// Coord is a cell's location. Y is 0 for the first line; api.proto says the numbering is stable when scrollback
// history is lost, so the Nth line stays the Nth line even if it is no longer the Nth visible one.
type Coord struct {
	X int32
	Y int64
}

// CellRange is a range of cells from Start to End, as api.proto defines CoordRange.
type CellRange struct {
	Start, End Coord
}

// ColumnRange is the column window api.proto puts beside a cell range: a location and a length. api.proto does not say
// more about what it limits.
type ColumnRange struct {
	Location, Length int64
}

// SelectionMode is how a sub-selection was made: by character, word, line and so on.
type SelectionMode int

// The selection modes api.proto defines, in its order and with its numbers.
const (
	SelectionCharacter SelectionMode = iota
	SelectionWord
	SelectionLine
	SelectionSmart
	SelectionBox
	SelectionWholeLine
)

// SubSelection is one selected region of a session.
type SubSelection struct {
	// Range is the selected cells.
	Range CellRange
	// Columns is the column window of the range, nil when iTerm2 gave none or none is to be sent.
	Columns *ColumnRange
	// Mode is how the region was selected.
	Mode SelectionMode
	// Connected is api.proto's connected flag; the proto does not explain it.
	Connected bool
}

// Selection is what a session has selected: zero or more sub-selections.
type Selection []SubSelection

// Selection returns the session's selection. An unknown session is a *StatusError with status INVALID_SESSION.
func (s *Session) Selection(ctx context.Context) (Selection, error) {
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_SelectionRequest{SelectionRequest: &apipb.SelectionRequest{
			Request: &apipb.SelectionRequest_GetSelectionRequest_{GetSelectionRequest: &apipb.SelectionRequest_GetSelectionRequest{
				SessionId: proto.String(s.ID),
			}},
		}},
	})
	if err != nil {
		return nil, err
	}
	body := resp.GetSelectionResponse()
	if err := checkStatus("Session.Selection", body.GetStatus()); err != nil {
		return nil, err
	}
	var out Selection
	for _, sub := range body.GetGetSelectionResponse().GetSelection().GetSubSelections() {
		out = append(out, subSelectionFrom(sub))
	}
	return out, nil
}

// SetSelection selects the given regions in the session. A range iTerm2 does not accept is a *StatusError with status
// INVALID_RANGE.
func (s *Session) SetSelection(ctx context.Context, selection Selection) error {
	sel := &apipb.Selection{}
	for _, sub := range selection {
		sel.SubSelections = append(sel.SubSelections, sub.proto())
	}
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_SelectionRequest{SelectionRequest: &apipb.SelectionRequest{
			Request: &apipb.SelectionRequest_SetSelectionRequest_{SetSelectionRequest: &apipb.SelectionRequest_SetSelectionRequest{
				SessionId: proto.String(s.ID),
				Selection: sel,
			}},
		}},
	})
	if err != nil {
		return err
	}
	return checkStatus("Session.SetSelection", resp.GetSelectionResponse().GetStatus())
}

func (s SubSelection) proto() *apipb.SubSelection {
	win := &apipb.WindowedCoordRange{CoordRange: &apipb.CoordRange{
		Start: &apipb.Coord{X: proto.Int32(s.Range.Start.X), Y: proto.Int64(s.Range.Start.Y)},
		End:   &apipb.Coord{X: proto.Int32(s.Range.End.X), Y: proto.Int64(s.Range.End.Y)},
	}}
	if s.Columns != nil {
		win.Columns = &apipb.Range{Location: proto.Int64(s.Columns.Location), Length: proto.Int64(s.Columns.Length)}
	}
	return &apipb.SubSelection{
		WindowedCoordRange: win,
		SelectionMode:      apipb.SelectionMode(s.Mode).Enum(),
		Connected:          proto.Bool(s.Connected),
	}
}

func subSelectionFrom(p *apipb.SubSelection) SubSelection {
	win := p.GetWindowedCoordRange()
	r := win.GetCoordRange()
	out := SubSelection{
		Range: CellRange{
			Start: Coord{X: r.GetStart().GetX(), Y: r.GetStart().GetY()},
			End:   Coord{X: r.GetEnd().GetX(), Y: r.GetEnd().GetY()},
		},
		Mode:      SelectionMode(p.GetSelectionMode()),
		Connected: p.GetConnected(),
	}
	if win.Columns != nil {
		out.Columns = &ColumnRange{Location: win.GetColumns().GetLocation(), Length: win.GetColumns().GetLength()}
	}
	return out
}
