The methods on this page exist on both `*iterm2.Conn` and
[`*iterm2.Persistent`](/events/#stay-connected-across-restarts). `conn` below is one from
`iterm2.Connect`.

## List what is open

```go include=site_snippets_test.go#hierarchy
```

`ListSessions` returns a snapshot. A session can close after you read it, and a request naming it
then fails with a `*StatusError` such as `SESSION_NOT_FOUND`. `Hierarchy.Sessions()` is the flat
list: every pane, including minimized ones, then the buried sessions that have no tab. `Session`,
`Tab` and `Window` on the hierarchy look one up by id and return nil when it is not there.

Some fields depend on the iTerm2 version: `Window.SelectedTabID` and `Tab.ActiveSessionID` are empty
on old releases, and `Tab.Group` is nil unless the tab is in a tab group.

## See how panes are arranged

`Tab.Sessions` lists panes left to right, top to bottom. `Tab.SplitTree()` keeps the shape: each
node is a pane or a split whose children sit side by side or are stacked.

```go include=site_snippets_test.go#splittree
```

Call it as `describe(tab.SplitTree(), 0)`. Positions and sizes are on each pane's `Session`; iTerm2
reports no divider positions.

## Create, split and activate

```go include=site_snippets_test.go#create
```

`SplitVertical` draws a vertical divider, so the panes are side by side. `SplitHorizontal` stacks
them. Set `Before` to put the new pane above or to the left. `SplitPane` can return ids together with
an error, when some sessions split and others could not. A tmux integration session returns none,
because tmux performs the split later.

If iTerm2 cannot use the `TabIndex` you gave, you get an `INVALID_TAB_INDEX` error but the tab has
already been created.

## Type into a session

`SendText(ctx, sessionID, text, suppressBroadcast)` types the text as though the user had, so end a
command with `\n` to run it. Pass `iterm2.SessionActive` for the focused session or
`iterm2.SessionAll` for every one. `suppressBroadcast` stops iTerm2's input broadcasting from
copying the text to other sessions.

## Close

```go include=site_snippets_test.go#close
```

`CloseTabs` and `CloseWindows` work the same way, as do the `Close` methods on `Session`, `Tab` and
`Window`. Closing several things can partly succeed.

## Variables

```go include=site_snippets_test.go#variables
```

Other scopes are `ScopeTab`, `ScopeWindow` and `ScopeApp`; the last needs no identifier.
`SetVariables` takes JSON values, so a string needs its quotes, and `SetStringVariable` adds them
for you. `iterm2.AllVariables` (`"*"`) asks for every variable as one JSON object.

## Session notes

`session.Note(ctx)` returns the note iTerm2 shows with a session: `Text`, `Visible` and `Collapsed`.
`session.SetNote(ctx, update)` changes it. A `SessionNoteUpdate` has a pointer for each field, and
a field left nil keeps its current value:

```go
text := "deploy is waiting on CI"
err := session.SetNote(ctx, iterm2.SessionNoteUpdate{Text: &text})
```

## Screen text

`ScreenText` returns the lines on a session's screen, and `TrailingText(ctx, n)` the last `n` lines
of its buffer, scrollback included:

```go include=site_snippets_test.go#screentext
```

Both return plain text. For styles or the cell each character sits in, send the request yourself.

## Tab order and colour presets

`conn.ReorderTabs(ctx, iterm2.TabOrder{WindowID: id, TabIDs: ids})` sets the order of tabs in one or more windows. A duplicate tab id is a `StatusError` with status `INVALID_ASSIGNMENT`, an unknown window `INVALID_WINDOW_ID` and an unknown tab `INVALID_TAB_ID`; `api.proto` does not say what happens to tabs left out of the list or whether a tab listed under another window moves there. `conn.ColorPresets(ctx)` lists the names of iTerm2's colour presets and `conn.ColorPreset(ctx, name)` returns a preset's `ColorSetting`s: a key, red, green, blue and alpha components and a colour space, as iTerm2 reports them.

## Calling iTerm2 functions

`conn.InvokeFunction(ctx, iterm2.InSession(id), invocation, timeout)` calls an iTerm2 function in a session, tab, window or the app (`InSession`, `InTab`, `InWindow`, `InApp`, or `OnMethod` for a method receiver) and returns its result as the JSON iTerm2 sent. A zero timeout lets iTerm2 choose. An error from iTerm2, a timeout among them, is an `*InvocationError` with iTerm2's status name and its reason text. `api.proto` does not define the invocation syntax beyond listing some methods, and none has been run against a real iTerm2.

## Focus

`conn.FocusState(ctx)` returns the notifications iTerm2 says "completely describe the state of every tab and window and the application itself". They are the `apipb.FocusChangedNotification` values a focus subscription delivers, so code that handles those handles these. `api.proto` does not say how to apply them or in what order.

## Status-bar popovers

`session.OpenStatusBarPopover(ctx, identifier, html, width, height)` opens a popover from a status-bar component in the session, showing `html` in a content area of that many points. An unknown component is a `StatusError` with status `INVALID_IDENTIFIER`. `api.proto` does not say whether the component must have been registered by this connection or which HTML iTerm2 draws, and neither has been run against a real iTerm2.

## tmux integration

`conn.TmuxConnections(ctx)` lists iTerm2's tmux integration connections and the session that owns each. `conn.TmuxCommand(ctx, connectionID, command)` sends a tmux command and returns its output; `api.proto` says no output means an error occurred, and that comes back as an `APIError`. `conn.SetTmuxWindowVisible(ctx, connectionID, windowID, visible)` shows or hides a window, and `conn.CreateTmuxWindow(ctx, connectionID, affinity)` creates one and returns the id of its tab; `affinity` is the proto's own field, which it does not explain. An unknown connection or window is a `StatusError` with status `INVALID_CONNECTION_ID` or `INVALID_WINDOW_ID`.

## Preferences

`conn.Preference(ctx, key)` reads one of iTerm2's global preferences as JSON, and says whether a value is assigned; `conn.SetPreference(ctx, key, value)` sets one, encoding `value` as JSON. A value iTerm2 rejects is a `StatusError` with status `BAD_JSON` or `INVALID_VALUE`. `conn.DefaultProfile(ctx)` and `conn.SetDefaultProfile(ctx, guid)` read and change the default profile; an unknown GUID is `BAD_GUID`. The keys are iTerm2's own and this package does not list them.

## Selection

`session.Selection(ctx)` returns what a session has selected as a list of `SubSelection`s, and `session.SetSelection(ctx, selection)` selects regions. A `SubSelection` has the `Range` of cells (`Coord`s with `Y` 0 for the first line), an optional `Columns` window, a `Mode` (`SelectionCharacter`, `SelectionWord`, `SelectionLine`, `SelectionSmart`, `SelectionBox`, `SelectionWholeLine`) and `Connected`, which `api.proto` does not explain. An unknown session is a `StatusError` with status `INVALID_SESSION` and a range iTerm2 rejects `INVALID_RANGE`.

## Screenshots

`session.Screenshot(ctx)` returns a PNG of the session's current screen, as `api.proto` describes it, for the whole screen as drawn rather than the text `ScreenText` gives.

## Broadcast domains

`conn.BroadcastDomains(ctx)` returns the session ids of each broadcast domain, the groups of sessions that receive each other's input, and `conn.SetBroadcastDomains(ctx, domains)` sets them. A session in two domains is a `StatusError` with status `BROADCAST_DOMAINS_NOT_DISJOINT`, sessions in different windows `SESSIONS_NOT_IN_SAME_WINDOW`, an unknown session `SESSION_NOT_FOUND`. `api.proto` does not say whether setting replaces the existing domains or adds to them, or what an empty list does; the list is sent as it is.

## Restarting a session and injecting output

`session.Restart(ctx, onlyIfExited)` restarts a session's command; with `onlyIfExited` a command that is still running is left alone and the call returns a `StatusError` with status `SESSION_NOT_RESTARTABLE`, which tmux integration sessions return too. `conn.Inject(ctx, data, ids...)` and `session.Inject(ctx, data)` write bytes into terminals as though the running program had produced them, in the proto's words; `SendText` is the call for text typed as the user. A session iTerm2 cannot find is named in the error; `api.proto` does not say whether the others were written to.

## Shell prompts

`session.Prompt(ctx, "")` describes the session's last shell prompt: its command, working directory, whether the command is `PromptEditing`, `PromptRunning` or `PromptFinished`, the exit status once it has finished, and iTerm2's id for the prompt, which `session.Prompt(ctx, id)` takes to ask for that prompt later. `session.PromptIDs(ctx, first, last)` lists a session's prompt ids, oldest first; empty `first` and `last` mean from the oldest to the newest. The cell ranges of the prompt, command and output are on `Prompt.Raw`. `api.proto` says iTerm2 gives this "if possible"; when it cannot, the error is a `StatusError` with status `PROMPT_UNAVAILABLE`.

## Transactions

`conn.Transaction(ctx, fn)` begins a transaction, runs `fn`, and ends it, also when `fn` fails, panics or the context is cancelled. `api.proto` says iTerm2's main loop does not advance while one is open, which freezes time, and to keep transactions short, so do not wait in `fn`. If a transaction is already open, the call returns a `StatusError` with status `ALREADY_IN_TRANSACTION` and `fn` does not run. What a reconnect does to an open transaction is not documented.

## The main menu

`conn.SelectMenuItem(ctx, id)` chooses an item of iTerm2's main menu as if it were clicked, and `conn.MenuItemState(ctx, id)` says whether it is checked and enabled without choosing it. The identifier is the one iTerm2 gives the item; this package does not list them and none has been checked against a real iTerm2. A disabled item is a `StatusError` with status `DISABLED`, and an unknown identifier one with `BAD_IDENTIFIER`.

## Saved arrangements

`conn.Arrangements(ctx)` lists the names of iTerm2's saved window arrangements. `conn.SaveArrangement(ctx, name, windowID)` saves the open windows, or only `windowID`'s tabs when you give one, and `conn.RestoreArrangement(ctx, name, windowID)` opens one, as tabs of that window when you give one. An unknown name is a `StatusError` with status `ARRANGEMENT_NOT_FOUND`.

## Profiles

`conn.ListProfiles(ctx, guids, properties...)` returns iTerm2's profiles, limited to those GUIDs when you give
any and to the properties you name. `session.ProfileProperties(ctx, keys...)` reads the profile a session is using,
as the session holds it. A `Profile` maps each property name to the JSON iTerm2 sent, and has `GUID()` and `Name()`
for the two you usually want. The names are in `SetProfilePropertyRequest` in `api.proto`. `session.SetProfileProperties(ctx, map[string]any{...})`
changes this session's copy only, and `conn.SetProfileProperties(ctx, guids, values)` changes the stored profiles with
those GUIDs. Values are encoded as JSON, so pass a Go string, number or bool as it is. An unknown GUID is a `StatusError` with
status `BAD_GUID`.

## Anything else in the API

`Conn.Do` sends any request in iTerm2's `api.proto` and returns the response. The Go types are in
the `apipb` package. This prints what is on a session's screen the long way, with the styles and cells
`ScreenText` leaves out available, using
`google.golang.org/protobuf/proto` and `github.com/taumatix/iterm2-go/apipb`:

```go include=site_snippets_test.go#screen
```

The comments in
[`proto/api.proto`](https://github.com/taumatix/iterm2-go/blob/main/proto/api.proto) say what each
request accepts.
