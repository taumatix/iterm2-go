package iterm2

import (
	"context"

	"github.com/taumatix/iterm2-go/apipb"
)

// BroadcastDomains returns the sessions of each broadcast domain: the groups of sessions that receive each other's
// input.
func (c api) BroadcastDomains(ctx context.Context) ([][]string, error) {
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_GetBroadcastDomainsRequest{GetBroadcastDomainsRequest: &apipb.GetBroadcastDomainsRequest{}},
	})
	if err != nil {
		return nil, err
	}
	var out [][]string
	for _, d := range resp.GetGetBroadcastDomainsResponse().GetBroadcastDomains() {
		out = append(out, d.GetSessionIds())
	}
	return out, nil
}

// SetBroadcastDomains sets the broadcast domains. A session in two domains is a *StatusError with status
// BROADCAST_DOMAINS_NOT_DISJOINT, sessions in different windows SESSIONS_NOT_IN_SAME_WINDOW, and an unknown session
// SESSION_NOT_FOUND. api.proto does not say whether this replaces the existing domains or adds to them, or what an
// empty list does; the list is sent as it is.
func (c api) SetBroadcastDomains(ctx context.Context, domains [][]string) error {
	req := &apipb.SetBroadcastDomainsRequest{}
	for _, ids := range domains {
		req.BroadcastDomains = append(req.BroadcastDomains, &apipb.BroadcastDomain{SessionIds: ids})
	}
	resp, err := c.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_SetBroadcastDomainsRequest{SetBroadcastDomainsRequest: req},
	})
	if err != nil {
		return err
	}
	return checkStatus("Conn.SetBroadcastDomains", resp.GetSetBroadcastDomainsResponse().GetStatus())
}
