package iterm2_test

// Code shown on the website (site/src). It is compiled with the tests so it
// cannot drift from the API, and none of it is run.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"

	"google.golang.org/protobuf/proto"

	iterm2 "github.com/taumatix/iterm2-go"
	"github.com/taumatix/iterm2-go/apipb"
)

func siteFrontPage(ctx context.Context) error {
	// site:begin front
	conn, err := iterm2.Connect(ctx, iterm2.WithAdvisoryName("dev-layout"))
	if err != nil {
		return err
	}
	defer conn.Close()

	tab, err := conn.CreateTab(ctx, iterm2.CreateTabOptions{})
	if err != nil {
		return err
	}
	right, err := conn.SplitPane(ctx, tab.SessionID, iterm2.SplitPaneOptions{
		Direction: iterm2.SplitVertical, // side by side
	})
	if err != nil {
		return err
	}
	if err := conn.SendText(ctx, tab.SessionID, "go test ./...\n", false); err != nil {
		return err
	}
	return conn.SendText(ctx, right[0], "git log --oneline\n", false)
	// site:end front
}

func siteHierarchy(ctx context.Context, conn *iterm2.Conn) error {
	// site:begin hierarchy
	h, err := conn.ListSessions(ctx)
	if err != nil {
		return err
	}
	for _, w := range h.Windows {
		for _, t := range w.Tabs {
			for _, s := range t.Sessions {
				fmt.Printf("window %s tab %s pane %s %q %dx%d\n",
					w.ID, t.ID, s.ID, s.Title, s.GridSize.Width, s.GridSize.Height)
			}
		}
	}
	// site:end hierarchy
	return nil
}

// site:begin splittree
func describe(n *iterm2.SplitNode, depth int) {
	if n == nil {
		return // iTerm2 sent no layout
	}
	pad := strings.Repeat("  ", depth)
	switch {
	case n.Session != nil:
		fmt.Printf("%spane %s\n", pad, n.Session.ID)
	case n.Vertical:
		fmt.Printf("%sside by side:\n", pad)
	default:
		fmt.Printf("%sstacked:\n", pad)
	}
	for _, c := range n.Children {
		describe(c, depth+1)
	}
}

// site:end splittree

func siteCreate(ctx context.Context, conn *iterm2.Conn, windowID string) error {
	// site:begin create
	background, first := false, uint32(0)
	tab, err := conn.CreateTab(ctx, iterm2.CreateTabOptions{
		WindowID:  windowID, // empty opens a new window
		TabIndex:  &first,   // needs WindowID
		SelectTab: &background,
		// Values are JSON, so a string keeps its quotes.
		CustomProfileProperties: map[string]string{"Name": `"build"`},
	})
	if err != nil {
		return err
	}

	// The new pane goes below this one.
	below, err := conn.SplitPane(ctx, tab.SessionID, iterm2.SplitPaneOptions{
		Direction: iterm2.SplitHorizontal,
	})
	if err != nil {
		return err
	}

	h, err := conn.ListSessions(ctx)
	if err != nil {
		return err
	}
	if s := h.Session(below[0]); s != nil {
		err = s.Activate(ctx, iterm2.ActivateOptions{
			ActivateApp:      true,
			OrderWindowFront: true,
			SelectTab:        true,
			SelectSession:    true,
		})
	}
	// site:end create
	return err
}

func siteClose(ctx context.Context, conn *iterm2.Conn, sessionIDs []string) error {
	// site:begin close
	// false: iTerm2 asks the user before closing a pane with a running job.
	err := conn.CloseSessions(ctx, false, sessionIDs...)

	var status *iterm2.StatusError
	if errors.As(err, &status) {
		// One StatusError per pane that stayed open; Op names it.
		log.Printf("%s: %s", status.Op, status.Status)
	}
	// site:end close
	return err
}

func siteVariables(ctx context.Context, conn *iterm2.Conn, s *iterm2.Session) error {
	// site:begin variables
	dir, ok, err := s.Variable(ctx, "path")
	if err != nil {
		return err
	}
	if ok {
		fmt.Println("working directory:", dir)
	}

	// Only names starting with "user." can be written.
	if err := s.SetVariable(ctx, "user.deployTarget", "staging"); err != nil {
		return err
	}

	// Several at once, as raw JSON. Unset variables are left out of the map.
	vars, err := conn.GetVariables(ctx, iterm2.ScopeSession, s.ID, "jobName", "user.deployTarget")
	if err != nil {
		return err
	}
	for name, raw := range vars {
		fmt.Println(name, string(raw))
	}
	// site:end variables
	return nil
}

func siteScreenText(ctx context.Context, session *iterm2.Session) error {
	// site:begin screentext
	lines, err := session.ScreenText(ctx)
	if err != nil {
		return err
	}
	for _, line := range lines {
		fmt.Println(line)
	}
	// The last 200 lines, scrollback included.
	recent, err := session.TrailingText(ctx, 200)
	if err != nil {
		return err
	}
	fmt.Println(len(recent), "lines")
	// site:end screentext
	return nil
}

func siteScreen(ctx context.Context, conn *iterm2.Conn, sessionID string) error {
	// site:begin screen
	resp, err := conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_GetBufferRequest{
			GetBufferRequest: &apipb.GetBufferRequest{
				Session:   proto.String(sessionID),
				LineRange: &apipb.LineRange{ScreenContentsOnly: proto.Bool(true)},
			},
		},
	})
	if err != nil {
		return err
	}
	// Do leaves the status for you to check.
	buf := resp.GetGetBufferResponse()
	if buf.GetStatus() != apipb.GetBufferResponse_OK {
		return fmt.Errorf("GetBuffer: %s", buf.GetStatus())
	}
	for _, line := range buf.GetContents() {
		fmt.Println(line.GetText())
	}
	// site:end screen
	return nil
}

func siteNewSessions(ctx context.Context, conn *iterm2.Conn) error {
	// site:begin newsessions
	sub, err := conn.SubscribeNewSessions(ctx)
	if err != nil {
		return err
	}
	defer sub.Unsubscribe(ctx)

	for n := range sub.C() {
		fmt.Println("new session:", n.GetNewSessionNotification().GetSessionId())
	}
	// The channel closed: the connection ended.
	return conn.Err()
	// site:end newsessions
}

func siteScreenUpdates(ctx context.Context, conn *iterm2.Conn, sessionID string) error {
	// site:begin subscribe
	sub, err := conn.Subscribe(ctx, &apipb.NotificationRequest{
		NotificationType: apipb.NotificationType_NOTIFY_ON_SCREEN_UPDATE.Enum(),
		Session:          proto.String(sessionID), // or iterm2.SessionAll
	})
	// site:end subscribe
	if err != nil {
		return err
	}
	return sub.Unsubscribe(ctx)
}

func siteVariableChanges(ctx context.Context, conn *iterm2.Conn, sessionID string) error {
	// site:begin varchanges
	sub, err := conn.SubscribeVariableChanges(ctx, iterm2.ScopeSession, sessionID, "path")
	if err != nil {
		return err
	}
	defer sub.Unsubscribe(ctx)

	for n := range sub.C() {
		v := n.GetVariableChangedNotification()
		// Every variable subscription on a connection receives every
		// variable change, so check which one this is.
		if v.GetIdentifier() != sessionID || v.GetName() != "path" {
			continue
		}
		fmt.Println("path is now", v.GetJsonNewValue())
	}
	// site:end varchanges
	return conn.Err()
}

func sitePersistent(ctx context.Context) error {
	// site:begin persistent
	p, err := iterm2.ConnectPersistent(ctx)
	if err != nil {
		return err // the first connection failed
	}
	defer p.Close()

	sub, err := p.SubscribeNewSessions(ctx) // stays open across reconnects
	if err != nil {
		return err
	}
	for {
		select {
		case n, ok := <-sub.C():
			if !ok {
				return sub.Err() // nil after Unsubscribe or Close
			}
			fmt.Println("new session:", n.GetNewSessionNotification().GetSessionId())
		case r := <-p.Reconnects():
			log.Printf("reconnected (%d so far): %v", r.Count, r.Cause)
			// Notifications posted while iTerm2 was away are lost, so
			// read the current state again.
			if _, err := p.ListSessions(ctx); err != nil {
				log.Print(err)
			}
		}
	}
	// site:end persistent
}

func siteRPC(ctx context.Context, conn *iterm2.Conn) error {
	// site:begin rpc
	reg, err := conn.RegisterRPC(ctx, iterm2.RPC{
		Name:      "greet",
		Arguments: []string{"who", "session_id"},
		// Filled from an iTerm2 variable when the caller leaves it out.
		Defaults: map[string]string{"session_id": "session.id"},
		Handler: func(ctx context.Context, args map[string]json.RawMessage) (any, error) {
			var who string
			if err := json.Unmarshal(args["who"], &who); err != nil {
				return nil, err // iTerm2 receives this as an exception
			}
			return "hello " + who, nil
		},
	})
	if err != nil {
		return err
	}
	defer reg.Unregister(ctx)

	<-conn.Done() // answer calls until the connection ends
	// site:end rpc
	return conn.Err()
}

func siteTitle(ctx context.Context, conn *iterm2.Conn) error {
	// site:begin title
	_, err := conn.RegisterTitleProvider(ctx, iterm2.TitleProvider{
		RPC: iterm2.RPC{
			Name:      "branch_title",
			Arguments: []string{"branch"},
			Defaults:  map[string]string{"branch": "user.gitBranch"},
			Handler: func(ctx context.Context, args map[string]json.RawMessage) (any, error) {
				var branch string
				_ = json.Unmarshal(args["branch"], &branch) // unset leaves it empty
				return "branch " + branch, nil              // must be a string
			},
		},
		DisplayName: "Git branch",
		Identifier:  "com.example.branch-title",
	})
	// site:end title
	return err
}

func siteContextMenu(ctx context.Context, conn *iterm2.Conn) error {
	// site:begin contextmenu
	_, err := conn.RegisterContextMenuItem(ctx, iterm2.ContextMenuItem{
		RPC: iterm2.RPC{
			Name:      "log_path",
			Arguments: []string{"path"},
			Defaults:  map[string]string{"path": "session.path"},
			Handler: func(ctx context.Context, args map[string]json.RawMessage) (any, error) {
				log.Println("chosen in", string(args["path"]))
				return nil, nil
			},
		},
		DisplayName: "Log this directory",
		Identifier:  "com.example.log-path",
	})
	// site:end contextmenu
	return err
}

func siteTool(ctx context.Context, conn *iterm2.Conn) error {
	// site:begin tool
	ln, err := net.Listen("tcp", "127.0.0.1:0") // loopback only
	if err != nil {
		return err
	}
	go func() {
		log.Print(http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "<h1>Hello from Go</h1>")
		})))
	}()

	err = conn.RegisterTool(ctx, iterm2.Tool{
		Name:       "My panel",
		Identifier: "com.example.mypanel",
		URL:        "http://" + ln.Addr().String() + "/",
		Reveal:     true, // show it even if it was registered before and hidden
	})
	// site:end tool
	return err
}
