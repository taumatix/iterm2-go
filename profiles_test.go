package iterm2_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
	"github.com/taumatix/iterm2-go/internal/fakeiterm"
)

func property(key, json string) *apipb.ProfileProperty {
	return &apipb.ProfileProperty{Key: proto.String(key), JsonValue: proto.String(json)}
}

// profileServer answers ListSessions with one pane, ListProfiles and GetProfileProperty with the
// given responses, and remembers the requests.
type profileServer struct {
	mu       sync.Mutex
	lists    []*apipb.ListProfilesRequest
	gets     []*apipb.GetProfilePropertyRequest
	listResp *apipb.ListProfilesResponse
	getResp  *apipb.GetProfilePropertyResponse
}

func (p *profileServer) option() fakeiterm.Option {
	return fakeiterm.WithHandler(func(req *apipb.ClientOriginatedMessage) *apipb.ServerOriginatedMessage {
		p.mu.Lock()
		defer p.mu.Unlock()
		switch {
		case req.GetListSessionsRequest() != nil:
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ListSessionsResponse{
				ListSessionsResponse: &apipb.ListSessionsResponse{Windows: []*apipb.ListSessionsResponse_Window{{
					WindowId: proto.String("w-1"),
					Tabs: []*apipb.ListSessionsResponse_Tab{{
						TabId: proto.String("t-1"),
						Root:  &apipb.SplitTreeNode{Links: []*apipb.SplitTreeNode_SplitTreeLink{sessionLink("s-1", "one")}},
					}},
				}}},
			}}
		case req.GetListProfilesRequest() != nil:
			p.lists = append(p.lists, proto.Clone(req.GetListProfilesRequest()).(*apipb.ListProfilesRequest))
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_ListProfilesResponse{ListProfilesResponse: p.listResp}}
		case req.GetGetProfilePropertyRequest() != nil:
			p.gets = append(p.gets, proto.Clone(req.GetGetProfilePropertyRequest()).(*apipb.GetProfilePropertyRequest))
			return &apipb.ServerOriginatedMessage{Submessage: &apipb.ServerOriginatedMessage_GetProfilePropertyResponse{GetProfilePropertyResponse: p.getResp}}
		}
		return nil
	})
}

func TestListProfilesReturnsEachProfilesProperties(t *testing.T) {
	p := &profileServer{listResp: &apipb.ListProfilesResponse{Profiles: []*apipb.ListProfilesResponse_Profile{
		{Properties: []*apipb.ProfileProperty{property("Guid", `"g-1"`), property("Name", `"Default"`)}},
		{Properties: []*apipb.ProfileProperty{property("Guid", `"g-2"`), property("Name", `"Build"`)}},
	}}}
	conn := connect(t, startFake(t, p.option()))

	got, err := conn.ListProfiles(testContext(t), []string{"g-1", "g-2"}, "Guid", "Name")
	require.NoError(t, err)

	require.Len(t, got, 2)
	assert.Equal(t, "g-1", got[0].GUID())
	assert.Equal(t, "Default", got[0].Name())
	assert.Equal(t, "Build", got[1].Name())
	assert.JSONEq(t, `"Build"`, string(got[1]["Name"]))
	require.Len(t, p.lists, 1)
	assert.Equal(t, []string{"g-1", "g-2"}, p.lists[0].GetGuids())
	assert.Equal(t, []string{"Guid", "Name"}, p.lists[0].GetProperties())
}

func TestListProfilesWithNoFilterAsksForEverything(t *testing.T) {
	p := &profileServer{listResp: &apipb.ListProfilesResponse{}}
	conn := connect(t, startFake(t, p.option()))

	got, err := conn.ListProfiles(testContext(t), nil)
	require.NoError(t, err)

	assert.Empty(t, got)
	assert.Empty(t, p.lists[0].GetGuids())
	assert.Empty(t, p.lists[0].GetProperties())
}

func TestSessionProfilePropertiesReadsTheSessionsCopy(t *testing.T) {
	p := &profileServer{getResp: &apipb.GetProfilePropertyResponse{
		Status:     apipb.GetProfilePropertyResponse_OK.Enum(),
		Properties: []*apipb.ProfileProperty{property("Name", `"Build"`), property("Columns", `120`)},
	}}
	conn := connect(t, startFake(t, p.option()))
	h, err := conn.ListSessions(testContext(t))
	require.NoError(t, err)
	s := h.Session("s-1")
	require.NotNil(t, s)

	got, err := s.ProfileProperties(testContext(t), "Name", "Columns")
	require.NoError(t, err)

	assert.Equal(t, "Build", got.Name())
	assert.JSONEq(t, `120`, string(got["Columns"]))
	require.Len(t, p.gets, 1)
	assert.Equal(t, "s-1", p.gets[0].GetSession())
	assert.Equal(t, []string{"Name", "Columns"}, p.gets[0].GetKeys())
}

func TestSessionProfilePropertiesReportsAStatusFailure(t *testing.T) {
	p := &profileServer{getResp: &apipb.GetProfilePropertyResponse{Status: apipb.GetProfilePropertyResponse_SESSION_NOT_FOUND.Enum()}}
	conn := connect(t, startFake(t, p.option()))
	h, err := conn.ListSessions(testContext(t))
	require.NoError(t, err)
	s := h.Session("s-1")

	_, err = s.ProfileProperties(testContext(t))

	var se *iterm2.StatusError
	require.True(t, errors.As(err, &se), "got %v", err)
	assert.Equal(t, "Session.ProfileProperties", se.Op)
}
