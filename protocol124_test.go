package iterm2_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

// A floating pane's session is not in its tab's split tree (api.proto,
// ListSessionsResponse.Tab.floating_panes, protocol 1.21), so it has to be
// listed on its own or it is invisible to every caller.
func TestListSessionsReportsFloatingPanes(t *testing.T) {
	srv := startFake(t, answerListSessions(&apipb.ListSessionsResponse{
		Windows: []*apipb.ListSessionsResponse_Window{{
			WindowId: proto.String("w-1"),
			Tabs: []*apipb.ListSessionsResponse_Tab{{
				TabId:           proto.String("t-1"),
				ActiveSessionId: proto.String("s-top"),
				Root: &apipb.SplitTreeNode{
					Links: []*apipb.SplitTreeNode_SplitTreeLink{sessionLink("s-tiled", "tiled")},
				},
				FloatingPanes: []*apipb.FloatingPane{
					{Session: sessionSummary("s-back", "back")},
					{Session: sessionSummary("s-top", "top")},
				},
				FloatingPanesHidden: proto.Bool(true),
			}},
		}},
	}))
	conn := connect(t, srv)

	h, err := conn.ListSessions(testContext(t))
	require.NoError(t, err)

	tab := h.Tab("t-1")
	require.NotNil(t, tab)
	require.Len(t, tab.FloatingSessions, 2)
	assert.Equal(t, "s-back", tab.FloatingSessions[0].ID, "back to front, as sent")
	assert.Equal(t, "s-top", tab.FloatingSessions[1].ID)
	assert.True(t, tab.FloatingHidden)

	require.Len(t, tab.Sessions, 1, "Sessions stays the split tree's panes")
	assert.Equal(t, tab.Sessions, tab.SplitTree().Panes())

	assert.NotNil(t, h.Session("s-back"))
	assert.Len(t, h.Sessions(), 3)
	require.NotNil(t, tab.ActiveSession(), "the focused pane may be a floating one")
	assert.Equal(t, "s-top", tab.ActiveSession().ID)
}

// api.proto: tab_group_parent_id is unset for a top-level group, and the other
// parent fields mean something only when it is set (protocol 1.24).
func TestListSessionsReportsAParentTabGroup(t *testing.T) {
	srv := startFake(t, answerListSessions(&apipb.ListSessionsResponse{
		Windows: []*apipb.ListSessionsResponse_Window{{
			WindowId: proto.String("w-1"),
			Tabs: []*apipb.ListSessionsResponse_Tab{
				{
					TabId:                   proto.String("t-nested"),
					TabGroupId:              proto.String("child"),
					TabGroupParentId:        proto.String("parent"),
					TabGroupParentName:      proto.String("release"),
					TabGroupParentColor:     proto.String("#00ff00"),
					TabGroupParentCollapsed: proto.Bool(true),
				},
				{
					TabId:              proto.String("t-top"),
					TabGroupId:         proto.String("g"),
					TabGroupParentName: proto.String("stray"),
				},
			},
		}},
	}))
	conn := connect(t, srv)

	h, err := conn.ListSessions(testContext(t))
	require.NoError(t, err)

	nested := h.Tab("t-nested").Group
	require.NotNil(t, nested)
	assert.Equal(t, "parent", nested.ParentID)
	assert.Equal(t, "release", nested.ParentName)
	assert.Equal(t, "#00ff00", nested.ParentColor)
	assert.True(t, nested.ParentCollapsed)

	top := h.Tab("t-top").Group
	require.NotNil(t, top)
	assert.Empty(t, top.ParentID)
	assert.Empty(t, top.ParentName)
}

func TestCreateTabAndSplitPaneSendAProfileGUID(t *testing.T) {
	tabs := newRecorder(&apipb.ServerOriginatedMessage{
		Submessage: &apipb.ServerOriginatedMessage_CreateTabResponse{
			CreateTabResponse: &apipb.CreateTabResponse{},
		},
	})
	conn := connect(t, startFake(t, tabs.option()))

	_, err := conn.CreateTab(testContext(t), iterm2.CreateTabOptions{ProfileGUID: "guid-1"})
	require.NoError(t, err)
	created := tabs.last(t).GetCreateTabRequest()
	assert.Equal(t, "guid-1", created.GetProfileGuid())
	assert.Nil(t, created.ProfileName)

	splits := newRecorder(&apipb.ServerOriginatedMessage{
		Submessage: &apipb.ServerOriginatedMessage_SplitPaneResponse{
			SplitPaneResponse: &apipb.SplitPaneResponse{
				Status: apipb.SplitPaneResponse_INVALID_PROFILE_GUID.Enum(),
			},
		},
	})
	conn = connect(t, startFake(t, splits.option()))

	_, err = conn.SplitPane(testContext(t), "s-1", iterm2.SplitPaneOptions{ProfileGUID: "guid-2"})
	var statusErr *iterm2.StatusError
	require.ErrorAs(t, err, &statusErr)
	assert.Equal(t, "INVALID_PROFILE_GUID", statusErr.Status)
	assert.Equal(t, "guid-2", splits.last(t).GetSplitPaneRequest().GetProfileGuid())
}

func TestRegisterContextMenuItemSendsSubmenuAndVisibility(t *testing.T) {
	host := newRPCHost()
	conn := connect(t, startFake(t, host.option()))

	plain, err := conn.RegisterContextMenuItem(testContext(t), copyPath)
	require.NoError(t, err)
	defer plain.Unregister(testContext(t))

	item := copyPath
	item.Name = "copy_path_in_submenu"
	item.Identifier = "com.example.copy-path-2"
	item.Submenu = "Paths"
	item.VisibleWhen = "user.flag == 1"
	nested, err := conn.RegisterContextMenuItem(testContext(t), item)
	require.NoError(t, err)
	defer nested.Unregister(testContext(t))

	got := host.registered()
	require.Len(t, got, 2)
	assert.Nil(t, got[0].GetContextMenuAttributes().Submenu, "unset stays unset")
	assert.Nil(t, got[0].GetContextMenuAttributes().VisibleWhen)
	assert.Equal(t, "Paths", got[1].GetContextMenuAttributes().GetSubmenu())
	assert.Equal(t, "user.flag == 1", got[1].GetContextMenuAttributes().GetVisibleWhen())
}
