package iterm2_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

func domainsReply(domains ...[]string) *apipb.ServerOriginatedMessage {
	resp := &apipb.GetBroadcastDomainsResponse{}
	for _, ids := range domains {
		resp.BroadcastDomains = append(resp.BroadcastDomains, &apipb.BroadcastDomain{SessionIds: ids})
	}
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_GetBroadcastDomainsResponse{GetBroadcastDomainsResponse: resp}}
}

func setDomainsReply(status apipb.SetBroadcastDomainsResponse_Status) *apipb.ServerOriginatedMessage {
	return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_SetBroadcastDomainsResponse{
		SetBroadcastDomainsResponse: &apipb.SetBroadcastDomainsResponse{Status: status.Enum()},
	}}
}

func TestBroadcastDomainsListsTheSessionsOfEachDomain(t *testing.T) {
	rec := newRecorder2(domainsReply([]string{"s-1", "s-2"}, []string{"s-3"}))
	conn := connect(t, startFake(t, rec.option()))

	got, err := conn.BroadcastDomains(testContext(t))
	require.NoError(t, err)

	assert.Equal(t, [][]string{{"s-1", "s-2"}, {"s-3"}}, got)
	assert.NotNil(t, rec.last(t).GetGetBroadcastDomainsRequest())
}

func TestSetBroadcastDomainsSendsEachDomain(t *testing.T) {
	rec := newRecorder2(setDomainsReply(apipb.SetBroadcastDomainsResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	require.NoError(t, conn.SetBroadcastDomains(testContext(t), [][]string{{"s-1", "s-2"}, {"s-3", "s-4"}}))

	got := rec.last(t).GetSetBroadcastDomainsRequest().GetBroadcastDomains()
	require.Len(t, got, 2)
	assert.Equal(t, []string{"s-1", "s-2"}, got[0].GetSessionIds())
	assert.Equal(t, []string{"s-3", "s-4"}, got[1].GetSessionIds())
}

func TestSetBroadcastDomainsReportsEachRefusal(t *testing.T) {
	for status, want := range map[apipb.SetBroadcastDomainsResponse_Status]string{
		apipb.SetBroadcastDomainsResponse_SESSION_NOT_FOUND:              "SESSION_NOT_FOUND",
		apipb.SetBroadcastDomainsResponse_BROADCAST_DOMAINS_NOT_DISJOINT: "BROADCAST_DOMAINS_NOT_DISJOINT",
		apipb.SetBroadcastDomainsResponse_SESSIONS_NOT_IN_SAME_WINDOW:    "SESSIONS_NOT_IN_SAME_WINDOW",
	} {
		rec := newRecorder2(setDomainsReply(status))
		conn := connect(t, startFake(t, rec.option()))

		err := conn.SetBroadcastDomains(testContext(t), [][]string{{"s-1"}})

		var se *iterm2.StatusError
		require.True(t, errors.As(err, &se), "got %v", err)
		assert.Equal(t, want, se.Status)
		assert.Equal(t, "Conn.SetBroadcastDomains", se.Op)
	}
}

func TestSetBroadcastDomainsSendsAnEmptyListAsItIs(t *testing.T) {
	rec := newRecorder2(setDomainsReply(apipb.SetBroadcastDomainsResponse_OK))
	conn := connect(t, startFake(t, rec.option()))

	require.NoError(t, conn.SetBroadcastDomains(testContext(t), nil))

	assert.Empty(t, rec.last(t).GetSetBroadcastDomainsRequest().GetBroadcastDomains())
}
