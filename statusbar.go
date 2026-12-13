package iterm2

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// KnobType is the kind of setting iTerm2 draws for a [StatusBarKnob].
type KnobType int

const (
	// KnobCheckbox is a check box.
	KnobCheckbox KnobType = iota + 1
	// KnobString is a text field.
	KnobString
	// KnobPositiveFloat is a field for a positive floating-point number.
	KnobPositiveFloat
	// KnobColor is a colour well.
	KnobColor
)

// StatusBarKnob is one setting iTerm2 draws for a [StatusBarComponent] in its configuration. api.proto does not
// say how the chosen value reaches the Handler, and nothing here has been run against a real iTerm2.
type StatusBarKnob struct {
	// Name is the label iTerm2 shows.
	Name string
	// Key identifies the setting. Required.
	Key string
	// Type is the kind of control. Required.
	Type KnobType
	// Placeholder is placeholder text for a text field. Optional.
	Placeholder string
	// Default is the starting value, encoded as JSON. Optional; nil sends none.
	Default any
}

func (k StatusBarKnob) proto() (*apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob, error) {
	if k.Key == "" {
		return nil, &APIError{Message: "RegisterStatusBarComponent: a knob needs a Key"}
	}
	var typ apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob_Type
	switch k.Type {
	case KnobCheckbox:
		typ = apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob_Checkbox
	case KnobString:
		typ = apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob_String
	case KnobPositiveFloat:
		typ = apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob_PositiveFloatingPoint
	case KnobColor:
		typ = apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob_Color
	default:
		return nil, &APIError{Message: fmt.Sprintf("RegisterStatusBarComponent: knob %q has an unknown Type %d", k.Key, k.Type)}
	}
	out := &apipb.RPCRegistrationRequest_StatusBarComponentAttributes_Knob{
		Key:  proto.String(k.Key),
		Type: typ.Enum(),
	}
	if k.Name != "" {
		out.Name = proto.String(k.Name)
	}
	if k.Placeholder != "" {
		out.Placeholder = proto.String(k.Placeholder)
	}
	if k.Default != nil {
		encoded, err := json.Marshal(k.Default)
		if err != nil {
			return nil, &APIError{Message: fmt.Sprintf("RegisterStatusBarComponent: knob %q default: %v", k.Key, err)}
		}
		out.JsonDefaultValue = proto.String(string(encoded))
	}
	return out, nil
}

// StatusBarComponent is an [RPC] registered in iTerm2's status-bar role, so iTerm2 calls it to draw a component
// of its status bar. api.proto does not say how the descriptions are used or what the Handler must return;
// Exemplar is a string, which suggests the result is text. None of this has been run against a real iTerm2.
//
// Defaults is how a component follows the session: map an argument to a variable such as "session.path", and
// iTerm2 calls the component again when that variable changes. Knobs (the settings iTerm2 draws for a
// component, see [StatusBarKnob]), icons and HTML output are not typed yet.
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

	// Knobs are the settings iTerm2 draws for the component. Optional.
	Knobs []StatusBarKnob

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
	for _, knob := range s.Knobs {
		k, err := knob.proto()
		if err != nil {
			return nil, err
		}
		attrs.Knobs = append(attrs.Knobs, k)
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
