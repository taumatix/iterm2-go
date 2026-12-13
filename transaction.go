package iterm2

import (
	"context"
	"errors"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// endTransactionTimeout bounds the request that ends a transaction. It is separate from the caller's context
// because a transaction freezes iTerm2's main loop, so the end must go out even when that context is done.
const endTransactionTimeout = 5 * time.Second

// Transaction begins a transaction, runs fn, and ends the transaction, whatever fn returns, including when
// it panics or its context is cancelled. api.proto says that while a transaction is open the app's main loop
// will not advance, which effectively freezes time, and to keep transactions short. Do not wait in fn.
//
// fn is given ctx and can use this connection's methods as usual. If a transaction is already open (this
// one or another client's) iTerm2 answers ALREADY_IN_TRANSACTION, which is returned as a *StatusError and fn
// is not run. An error from fn is returned, joined with the error of ending the transaction if that failed
// too. What a reconnect does to an open transaction is not documented, so on a [Persistent] do not rely on one
// surviving it.
func (c api) Transaction(ctx context.Context, fn func(context.Context) error) (err error) {
	if err := c.transaction(ctx, true); err != nil {
		return err
	}
	defer func() {
		endCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), endTransactionTimeout)
		defer cancel()
		if endErr := c.transaction(endCtx, false); endErr != nil {
			err = errors.Join(err, endErr)
		}
	}()
	return fn(ctx)
}

func (c api) transaction(ctx context.Context, begin bool) error {
	op := "Conn.Transaction"
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_TransactionRequest{TransactionRequest: &apipb.TransactionRequest{Begin: proto.Bool(begin)}},
	})
	if err != nil {
		return err
	}
	return checkStatus(op, resp.GetTransactionResponse().GetStatus())
}
