package iterm2_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

func invokeSuccess(result string) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_InvokeFunctionResponse{
		InvokeFunctionResponse: &apipb.InvokeFunctionResponse{Disposition: &apipb.InvokeFunctionResponse_Success_{
			Success: &apipb.InvokeFunctionResponse_Success{JsonResult: proto.String(result)},
		}},
	}}
}

func invokeFailure(status apipb.InvokeFunctionResponse_Status, reason string) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_InvokeFunctionResponse{
		InvokeFunctionResponse: &apipb.InvokeFunctionResponse{Disposition: &apipb.InvokeFunctionResponse_Error_{
			Error: &apipb.InvokeFunctionResponse_Error{Status: status.Enum(), ErrorReason: proto.String(reason)},
		}},
	}}
}

func TestInvokeFunctionReturnsTheJSONResult(t *testing.T) {
	rec := newRecorder2(invokeSuccess(`"hello"`))
	conn := connect(t, startFake(t, rec.option()))

	got, err := conn.InvokeFunction(testContext(t), iterm2.InSession("s-1"), "f(a: 1)", 3*time.Second)
	require.NoError(t, err)

	assert.JSONEq(t, `"hello"`, string(got))
	req := rec.last(t).GetInvokeFunctionRequest()
	assert.Equal(t, "s-1", req.GetSession().GetSessionId())
	assert.Equal(t, "f(a: 1)", req.GetInvocation())
	assert.InDelta(t, 3.0, req.GetTimeout(), 0.001)
}

func TestInvokeFunctionLeavesTheTimeoutUnsetWhenZero(t *testing.T) {
	rec := newRecorder2(invokeSuccess(`null`))
	conn := connect(t, startFake(t, rec.option()))

	_, err := conn.InvokeFunction(testContext(t), iterm2.InApp(), "f()", 0)
	require.NoError(t, err)

	req := rec.last(t).GetInvokeFunctionRequest()
	assert.NotNil(t, req.GetApp())
	assert.Nil(t, req.Timeout, "no timeout asked for: iTerm2 uses its own")
}

func TestInvokeFunctionContexts(t *testing.T) {
	for name, tc := range map[string]struct {
		in    iterm2.InvokeContext
		check func(*apipb.InvokeFunctionRequest) bool
	}{
		"tab":    {iterm2.InTab("t-1"), func(r *apipb.InvokeFunctionRequest) bool { return r.GetTab().GetTabId() == "t-1" }},
		"window": {iterm2.InWindow("w-1"), func(r *apipb.InvokeFunctionRequest) bool { return r.GetWindow().GetWindowId() == "w-1" }},
		"method": {iterm2.OnMethod("recv"), func(r *apipb.InvokeFunctionRequest) bool {
			return r.GetMethod().GetReceiver() == "recv"
		}},
	} {
		rec := newRecorder2(invokeSuccess(`null`))
		conn := connect(t, startFake(t, rec.option()))

		_, err := conn.InvokeFunction(testContext(t), tc.in, "f()", 0)
		require.NoError(t, err, name)
		assert.True(t, tc.check(rec.last(t).GetInvokeFunctionRequest()), name)
	}
}

func TestInvokeFunctionReportsItsFailureWithTheReason(t *testing.T) {
	rec := newRecorder2(invokeFailure(apipb.InvokeFunctionResponse_FAILED, "no such function"))
	conn := connect(t, startFake(t, rec.option()))

	_, err := conn.InvokeFunction(testContext(t), iterm2.InApp(), "f()", 0)

	var ie *iterm2.InvocationError
	require.True(t, errors.As(err, &ie), "got %v", err)
	assert.Equal(t, "FAILED", ie.Status)
	assert.Equal(t, "no such function", ie.Reason)
	assert.Contains(t, err.Error(), "no such function")
}

func TestInvokeFunctionNeedsAnInvocationAndAContext(t *testing.T) {
	rec := newRecorder2(invokeSuccess(`null`))
	conn := connect(t, startFake(t, rec.option()))

	_, err := conn.InvokeFunction(testContext(t), iterm2.InApp(), "", 0)
	assert.Error(t, err)
	_, err = conn.InvokeFunction(testContext(t), iterm2.InvokeContext{}, "f()", 0)
	assert.Error(t, err)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Empty(t, rec.requests, "nothing was sent")
}
