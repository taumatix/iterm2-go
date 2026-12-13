package iterm2

import (
	"context"
	"encoding/json"
	"time"

	"github.com/taumatix/iterm2-go/apipb"
)

// The typed requests, written once over [api] and offered by both *Conn and
// *Persistent. The bodies live in app.go and variables.go.

// ListSessions returns a snapshot of every window, tab and session.
func (c *Conn) ListSessions(ctx context.Context) (*Hierarchy, error) {
	return api{c}.ListSessions(ctx)
}

// CreateTab opens a new tab, or a new window when opts.WindowID is empty.
func (c *Conn) CreateTab(ctx context.Context, opts CreateTabOptions) (*NewTab, error) {
	return api{c}.CreateTab(ctx, opts)
}

// SendText types text into the session, as though the user had.
//
// The session may be [SessionAll] or [SessionActive]. suppressBroadcast keeps
// the text out of other sessions when the user has broadcasting switched on.
func (c *Conn) SendText(ctx context.Context, sessionID, text string, suppressBroadcast bool) error {
	return api{c}.SendText(ctx, sessionID, text, suppressBroadcast)
}

// SplitPane divides a session and returns the ids of the sessions created.
//
// More than one id comes back when sessionID is [SessionAll]. api.proto warns
// that a tmux integration session reports none, because the split happens only
// if and when the tmux server acts on it.
func (c *Conn) SplitPane(ctx context.Context, sessionID string, opts SplitPaneOptions) ([]string, error) {
	return api{c}.SplitPane(ctx, sessionID, opts)
}

// Activate brings iTerm2 to the front without selecting anything in particular.
func (c *Conn) Activate(ctx context.Context, opts ActivateOptions) error {
	return api{c}.Activate(ctx, opts)
}

// CloseSessions closes panes by id.
//
// force skips the confirmation iTerm2 would otherwise show for a session with a
// running job; without it, a user who declines leaves that session open and the
// call reports USER_DECLINED for it.
//
// iTerm2 answers with one status per target, so closing several can partly
// succeed. The returned error joins one [*StatusError] per target that failed,
// naming it, and is nil only when every one closed.
func (c *Conn) CloseSessions(ctx context.Context, force bool, ids ...string) error {
	return api{c}.CloseSessions(ctx, force, ids...)
}

// CloseTabs closes tabs by id. See [Conn.CloseSessions] for force and the
// per-target statuses.
func (c *Conn) CloseTabs(ctx context.Context, force bool, ids ...string) error {
	return api{c}.CloseTabs(ctx, force, ids...)
}

// CloseWindows closes windows by id. See [Conn.CloseSessions] for force and the
// per-target statuses.
func (c *Conn) CloseWindows(ctx context.Context, force bool, ids ...string) error {
	return api{c}.CloseWindows(ctx, force, ids...)
}

// GetVariables reads variables from one object.
//
// identifier names the session, tab or window, and is ignored for [ScopeApp].
// The returned values are JSON, exactly as iTerm2 sends them: a string variable
// arrives quoted. Use [Conn.GetStringVariable] when a string is what is wanted.
//
// The result is keyed by the requested name and omits any variable iTerm2
// reported as unset, which it does by sending JSON null.
//
// iTerm2 refuses to read more than one variable at once from [SessionAll] and
// answers MULTI_GET_DISALLOWED.
func (c *Conn) GetVariables(ctx context.Context, scope VariableScope, identifier string, names ...string) (map[string]json.RawMessage, error) {
	return api{c}.GetVariables(ctx, scope, identifier, names...)
}

// GetStringVariable reads one variable and decodes it as a string.
//
// It returns ok false when the variable is unset. A variable holding something
// other than a string — a number, or the object [AllVariables] returns — is an
// error, because silently rendering it would hide the mismatch.
func (c *Conn) GetStringVariable(ctx context.Context, scope VariableScope, identifier, name string) (value string, ok bool, err error) {
	return api{c}.GetStringVariable(ctx, scope, identifier, name)
}

// SetVariables writes variables on one object.
//
// Values must be JSON, so a string needs its quotes. iTerm2 rejects any name
// not beginning with "user." and answers INVALID_NAME, which arrives as a
// [*StatusError]: the built-in variables are iTerm2's to write, not a script's.
func (c *Conn) SetVariables(ctx context.Context, scope VariableScope, identifier string, values map[string]string) error {
	return api{c}.SetVariables(ctx, scope, identifier, values)
}

// SetStringVariable writes one string variable, doing the JSON quoting.
//
// The name must begin with "user." — see [Conn.SetVariables].
func (c *Conn) SetStringVariable(ctx context.Context, scope VariableScope, identifier, name, value string) error {
	return api{c}.SetStringVariable(ctx, scope, identifier, name, value)
}

// ListSessions is [Conn.ListSessions] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) ListSessions(ctx context.Context) (*Hierarchy, error) {
	return api{p}.ListSessions(ctx)
}

// CreateTab is [Conn.CreateTab] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) CreateTab(ctx context.Context, opts CreateTabOptions) (*NewTab, error) {
	return api{p}.CreateTab(ctx, opts)
}

// SendText is [Conn.SendText] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) SendText(ctx context.Context, sessionID, text string, suppressBroadcast bool) error {
	return api{p}.SendText(ctx, sessionID, text, suppressBroadcast)
}

// SplitPane is [Conn.SplitPane] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) SplitPane(ctx context.Context, sessionID string, opts SplitPaneOptions) ([]string, error) {
	return api{p}.SplitPane(ctx, sessionID, opts)
}

// Activate is [Conn.Activate] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) Activate(ctx context.Context, opts ActivateOptions) error {
	return api{p}.Activate(ctx, opts)
}

// CloseSessions is [Conn.CloseSessions] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) CloseSessions(ctx context.Context, force bool, ids ...string) error {
	return api{p}.CloseSessions(ctx, force, ids...)
}

// CloseTabs is [Conn.CloseTabs] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) CloseTabs(ctx context.Context, force bool, ids ...string) error {
	return api{p}.CloseTabs(ctx, force, ids...)
}

// CloseWindows is [Conn.CloseWindows] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) CloseWindows(ctx context.Context, force bool, ids ...string) error {
	return api{p}.CloseWindows(ctx, force, ids...)
}

// GetVariables is [Conn.GetVariables] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) GetVariables(ctx context.Context, scope VariableScope, identifier string, names ...string) (map[string]json.RawMessage, error) {
	return api{p}.GetVariables(ctx, scope, identifier, names...)
}

// GetStringVariable is [Conn.GetStringVariable] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) GetStringVariable(ctx context.Context, scope VariableScope, identifier, name string) (value string, ok bool, err error) {
	return api{p}.GetStringVariable(ctx, scope, identifier, name)
}

// SetVariables is [Conn.SetVariables] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) SetVariables(ctx context.Context, scope VariableScope, identifier string, values map[string]string) error {
	return api{p}.SetVariables(ctx, scope, identifier, values)
}

// SetStringVariable is [Conn.SetStringVariable] on whichever connection is current. It returns
// [ErrReconnecting] while iTerm2 is away; see [Persistent].
func (p *Persistent) SetStringVariable(ctx context.Context, scope VariableScope, identifier, name, value string) error {
	return api{p}.SetStringVariable(ctx, scope, identifier, name, value)
}

// ListProfiles returns iTerm2's profiles, limited to guids when there are any and to the named
// properties when there are any. Naming the properties keeps the answer small.
func (c *Conn) ListProfiles(ctx context.Context, guids []string, properties ...string) ([]Profile, error) {
	return api{c}.ListProfiles(ctx, guids, properties...)
}

// ListProfiles is [Conn.ListProfiles] on whichever connection is current.
func (p *Persistent) ListProfiles(ctx context.Context, guids []string, properties ...string) ([]Profile, error) {
	return api{p}.ListProfiles(ctx, guids, properties...)
}

// SetProfileProperties changes properties of the stored profiles with these GUIDs. See
// [Session.SetProfileProperties] for one session's copy only.
func (c *Conn) SetProfileProperties(ctx context.Context, guids []string, values map[string]any) error {
	return api{c}.SetProfileProperties(ctx, guids, values)
}

// SetProfileProperties is [Conn.SetProfileProperties] on whichever connection is current.
func (p *Persistent) SetProfileProperties(ctx context.Context, guids []string, values map[string]any) error {
	return api{p}.SetProfileProperties(ctx, guids, values)
}

// Arrangements returns the names of iTerm2's saved window arrangements.
func (c *Conn) Arrangements(ctx context.Context) ([]string, error) { return api{c}.Arrangements(ctx) }

// SaveArrangement saves the open windows, or only windowID's tabs, as a named arrangement.
func (c *Conn) SaveArrangement(ctx context.Context, name, windowID string) error {
	return api{c}.SaveArrangement(ctx, name, windowID)
}

// RestoreArrangement opens a saved arrangement, as tabs of windowID when one is given.
func (c *Conn) RestoreArrangement(ctx context.Context, name, windowID string) error {
	return api{c}.RestoreArrangement(ctx, name, windowID)
}

// Arrangements is [Conn.Arrangements] on whichever connection is current.
func (p *Persistent) Arrangements(ctx context.Context) ([]string, error) {
	return api{p}.Arrangements(ctx)
}

// SaveArrangement is [Conn.SaveArrangement] on whichever connection is current.
func (p *Persistent) SaveArrangement(ctx context.Context, name, windowID string) error {
	return api{p}.SaveArrangement(ctx, name, windowID)
}

// RestoreArrangement is [Conn.RestoreArrangement] on whichever connection is current.
func (p *Persistent) RestoreArrangement(ctx context.Context, name, windowID string) error {
	return api{p}.RestoreArrangement(ctx, name, windowID)
}

// SelectMenuItem chooses an item of iTerm2's main menu by the identifier iTerm2 gives it.
func (c *Conn) SelectMenuItem(ctx context.Context, identifier string) error {
	return api{c}.SelectMenuItem(ctx, identifier)
}

// MenuItemState reports whether a menu item is checked and enabled, without choosing it.
func (c *Conn) MenuItemState(ctx context.Context, identifier string) (MenuItemState, error) {
	return api{c}.MenuItemState(ctx, identifier)
}

// SelectMenuItem is [Conn.SelectMenuItem] on whichever connection is current.
func (p *Persistent) SelectMenuItem(ctx context.Context, identifier string) error {
	return api{p}.SelectMenuItem(ctx, identifier)
}

// MenuItemState is [Conn.MenuItemState] on whichever connection is current.
func (p *Persistent) MenuItemState(ctx context.Context, identifier string) (MenuItemState, error) {
	return api{p}.MenuItemState(ctx, identifier)
}

// Transaction runs fn between beginning and ending a transaction, which freezes iTerm2's main loop for the
// duration.
func (c *Conn) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return api{c}.Transaction(ctx, fn)
}

// Transaction is [Conn.Transaction] on whichever connection is current. What a reconnect does to an open
// transaction is not documented, so do not rely on one surviving it.
func (p *Persistent) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return api{p}.Transaction(ctx, fn)
}

// Inject writes data into the sessions' terminals as though the running program had produced it. A session
// iTerm2 cannot find is named in the error; api.proto does not say whether the others were written to.
func (c *Conn) Inject(ctx context.Context, data []byte, sessionIDs ...string) error {
	return api{c}.Inject(ctx, data, sessionIDs...)
}

// Inject is [Conn.Inject] on whichever connection is current.
func (p *Persistent) Inject(ctx context.Context, data []byte, sessionIDs ...string) error {
	return api{p}.Inject(ctx, data, sessionIDs...)
}

// ReorderTabs sets the order of tabs in windows. See [TabOrder].
func (c *Conn) ReorderTabs(ctx context.Context, orders ...TabOrder) error {
	return api{c}.ReorderTabs(ctx, orders...)
}

// ReorderTabs is [Conn.ReorderTabs] on whichever connection is current.
func (p *Persistent) ReorderTabs(ctx context.Context, orders ...TabOrder) error {
	return api{p}.ReorderTabs(ctx, orders...)
}

// ColorPresets lists the names of iTerm2's colour presets.
func (c *Conn) ColorPresets(ctx context.Context) ([]string, error) { return api{c}.ColorPresets(ctx) }

// ColorPreset returns the colours of the named colour preset.
func (c *Conn) ColorPreset(ctx context.Context, name string) ([]ColorSetting, error) {
	return api{c}.ColorPreset(ctx, name)
}

// ColorPresets is [Conn.ColorPresets] on whichever connection is current.
func (p *Persistent) ColorPresets(ctx context.Context) ([]string, error) {
	return api{p}.ColorPresets(ctx)
}

// ColorPreset is [Conn.ColorPreset] on whichever connection is current.
func (p *Persistent) ColorPreset(ctx context.Context, name string) ([]ColorSetting, error) {
	return api{p}.ColorPreset(ctx, name)
}

// InvokeFunction calls an iTerm2 function in ctx's scope and returns its JSON result. See [InvokeContext].
func (c *Conn) InvokeFunction(ctx context.Context, in InvokeContext, invocation string, timeout time.Duration) (json.RawMessage, error) {
	return api{c}.InvokeFunction(ctx, in, invocation, timeout)
}

// InvokeFunction is [Conn.InvokeFunction] on whichever connection is current.
func (p *Persistent) InvokeFunction(ctx context.Context, in InvokeContext, invocation string, timeout time.Duration) (json.RawMessage, error) {
	return api{p}.InvokeFunction(ctx, in, invocation, timeout)
}

// BroadcastDomains returns the sessions of each broadcast domain.
func (c *Conn) BroadcastDomains(ctx context.Context) ([][]string, error) {
	return api{c}.BroadcastDomains(ctx)
}

// SetBroadcastDomains sets the broadcast domains. See [Conn.BroadcastDomains] for reading them.
func (c *Conn) SetBroadcastDomains(ctx context.Context, domains [][]string) error {
	return api{c}.SetBroadcastDomains(ctx, domains)
}

// BroadcastDomains is [Conn.BroadcastDomains] on whichever connection is current.
func (p *Persistent) BroadcastDomains(ctx context.Context) ([][]string, error) {
	return api{p}.BroadcastDomains(ctx)
}

// SetBroadcastDomains is [Conn.SetBroadcastDomains] on whichever connection is current.
func (p *Persistent) SetBroadcastDomains(ctx context.Context, domains [][]string) error {
	return api{p}.SetBroadcastDomains(ctx, domains)
}

// Preference reads one of iTerm2's global preferences as JSON; ok is false when none is assigned.
func (c *Conn) Preference(ctx context.Context, key string) (json.RawMessage, bool, error) {
	return api{c}.Preference(ctx, key)
}

// SetPreference sets one of iTerm2's global preferences; value is encoded as JSON.
func (c *Conn) SetPreference(ctx context.Context, key string, value any) error {
	return api{c}.SetPreference(ctx, key, value)
}

// DefaultProfile returns the GUID of iTerm2's default profile.
func (c *Conn) DefaultProfile(ctx context.Context) (string, error) { return api{c}.DefaultProfile(ctx) }

// SetDefaultProfile makes the profile with this GUID the default.
func (c *Conn) SetDefaultProfile(ctx context.Context, guid string) error {
	return api{c}.SetDefaultProfile(ctx, guid)
}

// Preference is [Conn.Preference] on whichever connection is current.
func (p *Persistent) Preference(ctx context.Context, key string) (json.RawMessage, bool, error) {
	return api{p}.Preference(ctx, key)
}

// SetPreference is [Conn.SetPreference] on whichever connection is current.
func (p *Persistent) SetPreference(ctx context.Context, key string, value any) error {
	return api{p}.SetPreference(ctx, key, value)
}

// DefaultProfile is [Conn.DefaultProfile] on whichever connection is current.
func (p *Persistent) DefaultProfile(ctx context.Context) (string, error) {
	return api{p}.DefaultProfile(ctx)
}

// SetDefaultProfile is [Conn.SetDefaultProfile] on whichever connection is current.
func (p *Persistent) SetDefaultProfile(ctx context.Context, guid string) error {
	return api{p}.SetDefaultProfile(ctx, guid)
}

// TmuxConnections lists iTerm2's tmux integration connections.
func (c *Conn) TmuxConnections(ctx context.Context) ([]TmuxConnection, error) {
	return api{c}.TmuxConnections(ctx)
}

// TmuxCommand sends a tmux command over a connection and returns its output.
func (c *Conn) TmuxCommand(ctx context.Context, connectionID, command string) (string, error) {
	return api{c}.TmuxCommand(ctx, connectionID, command)
}

// SetTmuxWindowVisible shows or hides a tmux window.
func (c *Conn) SetTmuxWindowVisible(ctx context.Context, connectionID, windowID string, visible bool) error {
	return api{c}.SetTmuxWindowVisible(ctx, connectionID, windowID, visible)
}

// CreateTmuxWindow creates a tmux window and returns the id of its tab.
func (c *Conn) CreateTmuxWindow(ctx context.Context, connectionID, affinity string) (string, error) {
	return api{c}.CreateTmuxWindow(ctx, connectionID, affinity)
}

// TmuxConnections is [Conn.TmuxConnections] on whichever connection is current.
func (p *Persistent) TmuxConnections(ctx context.Context) ([]TmuxConnection, error) {
	return api{p}.TmuxConnections(ctx)
}

// TmuxCommand is [Conn.TmuxCommand] on whichever connection is current.
func (p *Persistent) TmuxCommand(ctx context.Context, connectionID, command string) (string, error) {
	return api{p}.TmuxCommand(ctx, connectionID, command)
}

// SetTmuxWindowVisible is [Conn.SetTmuxWindowVisible] on whichever connection is current.
func (p *Persistent) SetTmuxWindowVisible(ctx context.Context, connectionID, windowID string, visible bool) error {
	return api{p}.SetTmuxWindowVisible(ctx, connectionID, windowID, visible)
}

// CreateTmuxWindow is [Conn.CreateTmuxWindow] on whichever connection is current.
func (p *Persistent) CreateTmuxWindow(ctx context.Context, connectionID, affinity string) (string, error) {
	return api{p}.CreateTmuxWindow(ctx, connectionID, affinity)
}

// FocusState returns notifications that together describe which application, window, tab and session have focus.
func (c *Conn) FocusState(ctx context.Context) ([]*apipb.FocusChangedNotification, error) {
	return api{c}.FocusState(ctx)
}

// FocusState is [Conn.FocusState] on whichever connection is current.
func (p *Persistent) FocusState(ctx context.Context) ([]*apipb.FocusChangedNotification, error) {
	return api{p}.FocusState(ctx)
}
