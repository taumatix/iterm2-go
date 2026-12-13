package iterm2

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// InvokeContext is where an iTerm2 function is called: in a session, tab or window, in the app, or on a method of
// one. Build one with [InSession], [InTab], [InWindow], [InApp] or [OnMethod]. The zero value is refused.
type InvokeContext struct {
	set func(*apipb.InvokeFunctionRequest)
}

// InSession calls the function in the session with this id.
func InSession(id string) InvokeContext {
	return InvokeContext{func(r *apipb.InvokeFunctionRequest) {
		r.Context = &apipb.InvokeFunctionRequest_Session_{Session: &apipb.InvokeFunctionRequest_Session{SessionId: proto.String(id)}}
	}}
}

// InTab calls the function in the tab with this id.
func InTab(id string) InvokeContext {
	return InvokeContext{func(r *apipb.InvokeFunctionRequest) {
		r.Context = &apipb.InvokeFunctionRequest_Tab_{Tab: &apipb.InvokeFunctionRequest_Tab{TabId: proto.String(id)}}
	}}
}

// InWindow calls the function in the window with this id.
func InWindow(id string) InvokeContext {
	return InvokeContext{func(r *apipb.InvokeFunctionRequest) {
		r.Context = &apipb.InvokeFunctionRequest_Window_{Window: &apipb.InvokeFunctionRequest_Window{WindowId: proto.String(id)}}
	}}
}

// InApp calls the function in the application's scope.
func InApp() InvokeContext {
	return InvokeContext{func(r *apipb.InvokeFunctionRequest) {
		r.Context = &apipb.InvokeFunctionRequest_App_{App: &apipb.InvokeFunctionRequest_App{}}
	}}
}

// OnMethod sets the receiver of a method call. api.proto's comment on InvokeFunctionRequest.Method lists methods iTerm2
// defines and does not say how the receiver and the invocation relate, so this has not been run against a real iTerm2.
func OnMethod(receiver string) InvokeContext {
	return InvokeContext{func(r *apipb.InvokeFunctionRequest) {
		r.Context = &apipb.InvokeFunctionRequest_Method_{Method: &apipb.InvokeFunctionRequest_Method{Receiver: proto.String(receiver)}}
	}}
}

// InvocationError is a function call iTerm2 answered with an error. Status is iTerm2's own name for it (TIMEOUT,
// FAILED, REQUEST_MALFORMED or INVALID_ID) and Reason the text it gave, if any.
type InvocationError struct {
	Status string
	Reason string
}

func (e *InvocationError) Error() string {
	if e.Reason == "" {
		return fmt.Sprintf("iterm2: function call failed: %s", e.Status)
	}
	return fmt.Sprintf("iterm2: function call failed: %s: %s", e.Status, e.Reason)
}

// InvokeFunction calls an iTerm2 function, given as an invocation string, in in's scope and returns its result as the
// JSON iTerm2 sent. api.proto does not define the invocation syntax beyond listing some methods, and none has been run
// against a real iTerm2. A timeout of zero lets iTerm2 choose. An error from
// iTerm2, a timeout among them, is an *InvocationError.
//
// The response carries no OK status of its own: success and error are separate branches, so this does not use the
// status check the other calls do.
func (c api) InvokeFunction(ctx context.Context, in InvokeContext, invocation string, timeout time.Duration) (json.RawMessage, error) {
	if in.set == nil {
		return nil, errors.New("iterm2: InvokeFunction needs a context: use InSession, InTab, InWindow, InApp or OnMethod")
	}
	if invocation == "" {
		return nil, errors.New("iterm2: InvokeFunction needs an invocation")
	}
	req := &apipb.InvokeFunctionRequest{Invocation: proto.String(invocation)}
	in.set(req)
	if timeout > 0 {
		req.Timeout = proto.Float64(timeout.Seconds())
	}
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_InvokeFunctionRequest{InvokeFunctionRequest: req},
	})
	if err != nil {
		return nil, err
	}
	body := resp.GetInvokeFunctionResponse()
	if e := body.GetError(); e != nil {
		name := fmt.Sprintf("status %d", e.GetStatus())
		if v := e.GetStatus().Descriptor().Values().ByNumber(e.GetStatus().Number()); v != nil {
			name = string(v.Name())
		}
		return nil, &InvocationError{Status: name, Reason: e.GetErrorReason()}
	}
	if s := body.GetSuccess(); s != nil {
		return json.RawMessage(s.GetJsonResult()), nil
	}
	return nil, &APIError{Message: "InvokeFunction: iTerm2 answered with neither a result nor an error"}
}
