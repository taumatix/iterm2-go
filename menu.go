package iterm2

import (
	"context"
	"errors"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// MenuItemState is how a menu item stands: whether it carries a check mark and whether it can be chosen.
type MenuItemState struct {
	Checked bool
	Enabled bool
}

// SelectMenuItem chooses a menu item of iTerm2's main menu, as if it were clicked. The identifier is the
// one iTerm2 gives the item; this package does not list them, and none has been checked against a real
// iTerm2 yet. An item that is disabled is a *StatusError with status DISABLED, and an unknown identifier one with BAD_IDENTIFIER.
func (c api) SelectMenuItem(ctx context.Context, identifier string) error {
	_, err := c.menuItem(ctx, "Conn.SelectMenuItem", identifier, false)
	return err
}

// MenuItemState reports whether a menu item is checked and enabled without choosing it.
func (c api) MenuItemState(ctx context.Context, identifier string) (MenuItemState, error) {
	body, err := c.menuItem(ctx, "Conn.MenuItemState", identifier, true)
	if err != nil {
		return MenuItemState{}, err
	}
	return MenuItemState{Checked: body.GetChecked(), Enabled: body.GetEnabled()}, nil
}

func (c api) menuItem(ctx context.Context, op, identifier string, queryOnly bool) (*apipb.MenuItemResponse, error) {
	if identifier == "" {
		return nil, errors.New("iterm2: a menu item needs an identifier")
	}
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_MenuItemRequest{MenuItemRequest: &apipb.MenuItemRequest{
			Identifier: proto.String(identifier),
			QueryOnly:  proto.Bool(queryOnly),
		}},
	})
	if err != nil {
		return nil, err
	}
	body := resp.GetMenuItemResponse()
	if err := checkStatus(op, body.GetStatus()); err != nil {
		return nil, err
	}
	return body, nil
}
