package iterm2

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// TabOrder is the order tabs should have in one window.
type TabOrder struct {
	// WindowID is the window whose tabs are ordered. Required.
	WindowID string
	// TabIDs lists the tabs in the order they should appear.
	TabIDs []string
}

// ReorderTabs sets the order of tabs in windows. api.proto does not say whether listing a tab under another window
// moves it there. A duplicate tab id is a *StatusError with status INVALID_ASSIGNMENT, an unknown window INVALID_WINDOW_ID and an
// unknown tab INVALID_TAB_ID. api.proto does not say what iTerm2 does with tabs that a window has but the
// list leaves out, so list every tab you mean to keep.
func (c api) ReorderTabs(ctx context.Context, orders ...TabOrder) error {
	if len(orders) == 0 {
		return errors.New("iterm2: ReorderTabs needs at least one window's order")
	}
	req := &apipb.ReorderTabsRequest{}
	for i, order := range orders {
		if order.WindowID == "" {
			return fmt.Errorf("iterm2: ReorderTabs: order %d has no WindowID", i)
		}
		req.Assignments = append(req.Assignments, &apipb.ReorderTabsRequest_Assignment{
			WindowId: proto.String(order.WindowID),
			TabIds:   order.TabIDs,
		})
	}
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_ReorderTabsRequest{ReorderTabsRequest: req},
	})
	if err != nil {
		return err
	}
	return checkStatus("Conn.ReorderTabs", resp.GetReorderTabsResponse().GetStatus())
}
