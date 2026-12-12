package iterm2

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// ScreenText returns the text of the lines on the session's screen, top to bottom. Styles, and the
// mapping of characters to cells, are left out; use [Conn.Do] with a GetBufferRequest for those.
func (s *Session) ScreenText(ctx context.Context) ([]string, error) {
	return s.bufferText(ctx, "Session.ScreenText", &apipb.LineRange{ScreenContentsOnly: proto.Bool(true)})
}

// TrailingText returns the text of the last n lines of the session's buffer, which can reach back
// into scrollback. n must be positive.
func (s *Session) TrailingText(ctx context.Context, n int) ([]string, error) {
	if n <= 0 {
		return nil, fmt.Errorf("iterm2: TrailingText needs a positive number of lines, got %d", n)
	}
	return s.bufferText(ctx, "Session.TrailingText", &apipb.LineRange{TrailingLines: proto.Int32(int32(n))})
}

func (s *Session) bufferText(ctx context.Context, op string, lineRange *apipb.LineRange) ([]string, error) {
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_GetBufferRequest{GetBufferRequest: &apipb.GetBufferRequest{
			Session:   proto.String(s.ID),
			LineRange: lineRange,
		}},
	})
	if err != nil {
		return nil, err
	}
	buf := resp.GetGetBufferResponse()
	if err := checkStatus(op, buf.GetStatus()); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(buf.GetContents()))
	for _, line := range buf.GetContents() {
		out = append(out, line.GetText())
	}
	return out, nil
}
