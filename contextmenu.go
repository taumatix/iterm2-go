package iterm2

import (
	"context"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// ContextMenuItem is an [RPC] offered as an item in a session's context menu,
// labelled DisplayName. Choosing it calls the Handler; map arguments to
// session variables in Defaults, such as "session.path", to act on the session
// the menu was opened on. iTerm2 does not show the result.
type ContextMenuItem struct {
	RPC

	// DisplayName is the menu item's label.
	DisplayName string

	// Identifier must be unique among context-menu items; api.proto asks for a
	// reverse-DNS name, such as com.example.copy-path.
	Identifier string

	// Submenu, when set, puts the item in a submenu with this title, shared
	// with every script's items that name it. Needs protocol 1.23.
	Submenu string

	// VisibleWhen, when set, is an expression evaluated in the clicked
	// session's scope as the menu opens; the item shows only for a true or
	// nonzero result. A string result hides it, so compare a flag set from the
	// shell: user.flag == 1. It must not call functions. Needs protocol 1.23;
	// an older iTerm2 ignores it and always shows the item.
	VisibleWhen string
}

func (m ContextMenuItem) request() (*apipb.NotificationRequest, error) {
	switch {
	case m.DisplayName == "":
		return nil, &APIError{Message: "RegisterContextMenuItem: DisplayName is required"}
	case m.Identifier == "":
		return nil, &APIError{Message: "RegisterContextMenuItem: Identifier is required"}
	}
	req, err := m.RPC.request()
	if err != nil {
		return nil, err
	}
	attrs := &apipb.RPCRegistrationRequest_ContextMenuAttributes{
		DisplayName:      proto.String(m.DisplayName),
		UniqueIdentifier: proto.String(m.Identifier),
	}
	if m.Submenu != "" {
		attrs.Submenu = proto.String(m.Submenu)
	}
	if m.VisibleWhen != "" {
		attrs.VisibleWhen = proto.String(m.VisibleWhen)
	}
	reg := req.GetRpcRegistrationRequest()
	reg.Role = apipb.RPCRegistrationRequest_CONTEXT_MENU.Enum()
	reg.RoleSpecificAttributes = &apipb.RPCRegistrationRequest_ContextMenuAttributes_{
		ContextMenuAttributes: attrs,
	}
	return req, nil
}

// RegisterContextMenuItem adds m to iTerm2's session context menu and answers
// its calls until it is unregistered or the connection ends.
func (c *Conn) RegisterContextMenuItem(ctx context.Context, m ContextMenuItem) (*RPCRegistration, error) {
	req, err := m.request()
	if err != nil {
		return nil, err
	}
	sub, err := c.Subscribe(ctx, req)
	if err != nil {
		return nil, err
	}
	return serveRPC(c, m.RPC, sub.C(), sub.Unsubscribe, c.Done, func() error { return nil }), nil
}

// RegisterContextMenuItem is [Conn.RegisterContextMenuItem] on a Persistent:
// the item is registered again on every new connection.
func (p *Persistent) RegisterContextMenuItem(ctx context.Context, m ContextMenuItem) (*RPCRegistration, error) {
	req, err := m.request()
	if err != nil {
		return nil, err
	}
	sub, err := p.Subscribe(ctx, req)
	if err != nil {
		return nil, err
	}
	return serveRPC(p, m.RPC, sub.C(), sub.Unsubscribe, p.currentConnGone, sub.Err), nil
}
