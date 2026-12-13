package iterm2

import (
	"context"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// StatusBarComponent is an [RPC] registered in iTerm2's status-bar role, so iTerm2 calls it to draw a component
// of its status bar. api.proto does not say how the descriptions are used or what the Handler must return;
// Exemplar is a string, which suggests the result is text. None of this has been run against a real iTerm2.
//
// Defaults is how a component follows the session: map an argument to a variable such as "session.path", and
// iTerm2 calls the component again when that variable changes. Knobs (the settings iTerm2 draws for a
// component), icons and HTML output are not typed yet.
type StatusBarComponent struct {
	RPC

	// ShortDescription is the component's short description, as api.proto names it. Required.
	ShortDescription string

	// DetailedDescription is the longer description. Optional.
	DetailedDescription string

	// Exemplar is a sample of what the component shows, as api.proto names it. Optional.
	Exemplar string

	// UpdateCadence is sent as a number of seconds. api.proto types update_cadence as a float and names no unit,
	// so seconds is this package's assumption and unchecked. Zero sends none and leaves it to iTerm2; it must
	// not be negative.
	UpdateCadence time.Duration

	// Identifier must be unique among status-bar components; api.proto asks for a reverse-DNS name, such as
	// com.example.git-branch.
	Identifier string
}

func (s StatusBarComponent) request() (*apipb.NotificationRequest, error) {
	switch {
	case s.ShortDescription == "":
		return nil, &APIError{Message: "RegisterStatusBarComponent: ShortDescription is required"}
	case s.Identifier == "":
		return nil, &APIError{Message: "RegisterStatusBarComponent: Identifier is required"}
	case s.UpdateCadence < 0:
		return nil, &APIError{Message: "RegisterStatusBarComponent: UpdateCadence must not be negative"}
	}
	req, err := s.RPC.request()
	if err != nil {
		return nil, err
	}
	attrs := &apipb.RPCRegistrationRequest_StatusBarComponentAttributes{
		ShortDescription: proto.String(s.ShortDescription),
		UniqueIdentifier: proto.String(s.Identifier),
	}
	if s.DetailedDescription != "" {
		attrs.DetailedDescription = proto.String(s.DetailedDescription)
	}
	if s.Exemplar != "" {
		attrs.Exemplar = proto.String(s.Exemplar)
	}
	if s.UpdateCadence > 0 {
		attrs.UpdateCadence = proto.Float32(float32(s.UpdateCadence.Seconds()))
	}
	reg := req.GetRpcRegistrationRequest()
	reg.Role = apipb.RPCRegistrationRequest_STATUS_BAR_COMPONENT.Enum()
	reg.RoleSpecificAttributes = &apipb.RPCRegistrationRequest_StatusBarComponentAttributes_{
		StatusBarComponentAttributes: attrs,
	}
	return req, nil
}

// RegisterStatusBarComponent registers s in iTerm2's status-bar role and answers its calls until it is
// unregistered or the connection ends.
func (c *Conn) RegisterStatusBarComponent(ctx context.Context, s StatusBarComponent) (*RPCRegistration, error) {
	req, err := s.request()
	if err != nil {
		return nil, err
	}
	sub, err := c.Subscribe(ctx, req)
	if err != nil {
		return nil, err
	}
	return serveRPC(c, s.RPC, sub.C(), sub.Unsubscribe, c.Done, func() error { return nil }), nil
}

// RegisterStatusBarComponent is [Conn.RegisterStatusBarComponent] on a Persistent: the component is registered
// again on every new connection.
func (p *Persistent) RegisterStatusBarComponent(ctx context.Context, s StatusBarComponent) (*RPCRegistration, error) {
	req, err := s.request()
	if err != nil {
		return nil, err
	}
	sub, err := p.Subscribe(ctx, req)
	if err != nil {
		return nil, err
	}
	return serveRPC(p, s.RPC, sub.C(), sub.Unsubscribe, p.currentConnGone, sub.Err), nil
}
