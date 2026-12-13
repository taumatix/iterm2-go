package iterm2_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
	"github.com/taumatix/iterm2-go/internal/fakeiterm"
)

// txServer answers TransactionRequests with a status and records what arrived, in order: "begin",
// "end", or "other" for anything else.
type txServer struct {
	mu     sync.Mutex
	events []string
	status apipb.TransactionResponse_Status
}

func (s *txServer) option() fakeiterm.Option {
	return fakeiterm.WithHandler(func(req *apipb.ClientOriginatedMessage) *apipb.ServerOriginatedMessage {
		s.mu.Lock()
		defer s.mu.Unlock()
		if tr := req.GetTransactionRequest(); tr != nil {
			if tr.GetBegin() {
				s.events = append(s.events, "begin")
			} else {
				s.events = append(s.events, "end")
			}
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_TransactionResponse{
				TransactionResponse: &apipb.TransactionResponse{Status: s.status.Enum()},
			}}
		}
		s.events = append(s.events, "other")
		return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ListSessionsResponse{
			ListSessionsResponse: &apipb.ListSessionsResponse{},
		}}
	})
}

func (s *txServer) seen() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.events...)
}

func TestTransactionRunsItsFunctionBetweenBeginAndEnd(t *testing.T) {
	s := &txServer{status: apipb.TransactionResponse_OK}
	conn := connect(t, startFake(t, s.option()))

	err := conn.Transaction(testContext(t), func(ctx context.Context) error {
		_, err := conn.ListSessions(ctx)
		return err
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"begin", "other", "end"}, s.seen())
}

func TestTransactionEndsWhenItsFunctionFailsAndReturnsThatError(t *testing.T) {
	s := &txServer{status: apipb.TransactionResponse_OK}
	conn := connect(t, startFake(t, s.option()))
	boom := errors.New("boom")

	err := conn.Transaction(testContext(t), func(context.Context) error { return boom })

	assert.ErrorIs(t, err, boom)
	assert.Equal(t, []string{"begin", "end"}, s.seen())
}

// A transaction freezes iTerm2's main loop, so the end must be sent even when the caller's context is
// already cancelled by the time the function returns.
func TestTransactionEndsEvenWhenTheContextIsCancelledInside(t *testing.T) {
	s := &txServer{status: apipb.TransactionResponse_OK}
	conn := connect(t, startFake(t, s.option()))
	ctx, cancel := context.WithCancel(testContext(t))

	_ = conn.Transaction(ctx, func(context.Context) error {
		cancel()
		return ctx.Err()
	})

	assert.Equal(t, []string{"begin", "end"}, s.seen())
}

func TestTransactionEndsWhenItsFunctionPanics(t *testing.T) {
	s := &txServer{status: apipb.TransactionResponse_OK}
	conn := connect(t, startFake(t, s.option()))

	assert.Panics(t, func() {
		_ = conn.Transaction(testContext(t), func(context.Context) error { panic("bug") })
	})

	assert.Equal(t, []string{"begin", "end"}, s.seen())
}

func TestTransactionDoesNotRunItsFunctionWhenOneIsAlreadyOpen(t *testing.T) {
	s := &txServer{status: apipb.TransactionResponse_ALREADY_IN_TRANSACTION}
	conn := connect(t, startFake(t, s.option()))
	ran := false

	err := conn.Transaction(testContext(t), func(context.Context) error { ran = true; return nil })

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "ALREADY_IN_TRANSACTION", se.Status)
	assert.False(t, ran)
	assert.Equal(t, []string{"begin"}, s.seen(), "nothing to end: it never began")
}
