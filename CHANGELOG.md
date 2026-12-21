# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project uses
[semantic versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.11.0] - 2026-12-21

No exported name was removed or changed (compared package by package against v0.10.0 with `apidiff`). One fix turns something silent into an error: `Subscribe` with `SessionActive` for a keystroke, screen, prompt, custom-escape or location subscription used to be accepted and never delivered; it now returns an error that says to pass a session id or `SessionAll`. Everything in this release was tested against a fake iTerm2 and not against a real one.

### Added

- **`Conn.FocusState`.** Returns the `FocusChangedNotification`s that describe which application, window, tab and session have focus, the same values a focus subscription delivers. Also on `Persistent`; not on `Client`. Before, it took a hand-built `FocusRequest` through `Conn.Do`.
- **`Session.OpenStatusBarPopover`.** Opens a popover from a status-bar component with some HTML and a size in points. `INVALID_IDENTIFIER` and the other refusals are `*StatusError`s; a missing identifier, empty HTML or a non-positive size is refused before anything is sent. Before, it took a hand-built `StatusBarComponentRequest` through `Conn.Do`. `NOT_VISIBLE`, a status iTerm2's protocol gained on 2026-12-16, is named in the error: a component that is not on screen (hidden by the layout, in an unselected tab or in a buried session) is refused with it.
- **`Conn.TmuxConnections`, `TmuxCommand`, `SetTmuxWindowVisible` and `CreateTmuxWindow`.** List iTerm2's tmux integration connections, send a tmux command and read its output, show or hide a tmux window, and create one. A command with no output is an `*APIError`, as `api.proto` says it is an error; unknown connections and windows are `*StatusError`s. All four are also on `Persistent`; none is on `Client`.
- **`Conn.Preference`, `SetPreference`, `DefaultProfile` and `SetDefaultProfile`.** Read and set iTerm2's global preferences (values as JSON) and its default profile. Bad JSON, an illegal value and an unknown profile GUID are `*StatusError`s, and an answer of the wrong shape is an `*APIError`. All four are also on `Persistent`; none is on `Client`.
- **`Session.Selection` and `SetSelection`.** Read what a session has selected, and select regions: cell ranges with an optional column window, a selection mode and the `connected` flag, mirroring `api.proto`. `INVALID_SESSION` and `INVALID_RANGE` are `*StatusError`s. Before, both took a hand-built `SelectionRequest` through `Conn.Do`.
- **`Session.Screenshot`.** A PNG of the session's current screen. A failure iTerm2 reports is a `*StatusError`; an OK answer with no image is an `*APIError`. Before, it took a hand-built `ScreenshotRequest` through `Conn.Do`.
- **`Conn.BroadcastDomains` and `SetBroadcastDomains`.** Read the groups of sessions that receive each other's input, and set them. Overlapping domains, sessions in different windows and unknown sessions are `*StatusError`s. `api.proto` does not say whether setting replaces or adds, so the list is sent as given. Both are also on `Persistent`; neither is on `Client`.
- **`Conn.InvokeFunction`.** Calls an iTerm2 function, in a session, tab, window or app scope or on a method receiver, and returns its JSON result. An error from iTerm2 is an `*InvocationError` with its status and reason. A timeout of zero lets iTerm2 choose. Also on `Persistent`; not on `Client`. `api.proto` does not define the invocation syntax, so nothing here checks it.
- **`Conn.ReorderTabs`, `ColorPresets` and `ColorPreset`.** Set the order of tabs in windows, list iTerm2's colour presets, and read one preset's colours. A duplicate tab, an unknown window or an unknown tab, and a missing preset, are `*StatusError`s. All three are also on `Persistent`; none is on `Client`.
- **`Session.PromptIDs`.** Lists the ids of a session's prompts, oldest first, which `Session.Prompt` takes to describe one; two ids bound the list. `SESSION_NOT_FOUND` is a `*StatusError`.
- **`Session.Restart`, `Conn.Inject` and `Session.Inject`.** Restart a session's command (only if it has exited, when asked), and write bytes into terminals as though the running program had produced them. `Inject` takes several sessions and names the ones iTerm2 could not find; `api.proto` does not say whether the others were written to. `Conn.Inject` is also on `Persistent`; neither is on `Client`.
- **`StatusBarComponent.Icons` and `HTML`.** The last parts of a status-bar component: images with a scale each, and the HTML format in place of plain text. An icon without data or a positive scale is refused before anything is sent. `api.proto` does not say which image formats iTerm2 reads or which HTML it draws, so neither is checked.
- **`StatusBarComponent.Knobs`.** The settings iTerm2 draws for a status-bar component: a check box, a text field, a positive number or a colour, each with a key, a label, an optional placeholder and an optional default (encoded as JSON). A knob without a key or with an unknown type is refused before anything is sent. How a chosen value reaches the handler is not in `api.proto` and not covered here.
- **`RegisterStatusBarComponent`.** Registers an RPC in iTerm2's status-bar role, with a short and a detailed description, an exemplar, an update cadence and an identifier, on a `Conn` and, registered again after every reconnect, on a `Persistent`. Knobs, icons and HTML output are not typed yet. `UpdateCadence` is sent as seconds, which `api.proto` does not state.
- **`Session.Prompt`.** Describes a shell prompt of a session: its command, working directory, state (editing, running or finished), exit status when iTerm2 gives one, and id; ask for an earlier prompt by that id. The cell ranges are on `Prompt.Raw`. `PROMPT_UNAVAILABLE` is a `*StatusError`. Before, it took a hand-built `GetPromptRequest` through `Conn.Do`.
- **`Conn.Transaction`.** Runs a function between beginning and ending a transaction, which freezes iTerm2's main loop for the duration. The end is sent whatever the function does, including panic or a cancelled context, because iTerm2's main loop does not advance while a transaction is open. If one is already open the function does not run and the error is a `*StatusError` with status `ALREADY_IN_TRANSACTION`. Also on `Persistent`; not on `Client`. Before, it took two hand-built requests through `Conn.Do`.
- **`Conn.SelectMenuItem` and `Conn.MenuItemState`.** Choose an item of iTerm2's main menu by identifier, or read whether it is checked and enabled without choosing it. A disabled item is a `*StatusError` with status `DISABLED`. Before, both took a hand-built `MenuItemRequest` through `Conn.Do`. Both are also on `Persistent`; neither is on the `Client` interface.
- **`Conn.Arrangements`, `SaveArrangement` and `RestoreArrangement`.** List, save and restore iTerm2's saved window arrangements. A window id limits a save to that window's tabs, and a restore to opening them in that window. Before, each took a hand-built request through `Conn.Do`. All three are also on `Persistent`; none is on the `Client` interface.
- **`Session.SetProfileProperties` and `Conn.SetProfileProperties`.** Change properties of one session's copy of its profile, or of the stored profiles with given GUIDs. Values are encoded as JSON for you, the request is the same every time for the same map, and an unknown GUID is a `*StatusError` with status `BAD_GUID`. `Conn.SetProfileProperties` is also on `Persistent`. With `ListProfiles` and `Session.ProfileProperties` this finishes the typed profile calls.
- **`Conn.ListProfiles` and `Session.ProfileProperties`.** Read iTerm2's profiles, or the profile a session is using, as a `Profile`: property names to the JSON iTerm2 sent, with `GUID()` and `Name()`. Before, both took a hand-built request through `Conn.Do`. Changing a profile is not typed yet. `ListProfiles` is also on `Persistent`; neither is on the `Client` interface.
- **`Session.ScreenText` and `Session.TrailingText`.** The text of the lines on a session's screen, and of its last n lines including scrollback. Before, this took a hand-built `GetBufferRequest` through `Conn.Do`, which stays for styles. Both methods are on `Session`, so they work on a `Conn` and a `Persistent`.
- **`Session.Note` and `SetNote`.** Read and change the note iTerm2 shows with a session: its text, whether it is visible and whether it is collapsed. `SetNote` takes a `SessionNoteUpdate` whose nil fields are left as they are. Both methods are on `Session`, so they work on a `Conn` and a `Persistent` alike.
- **`RPCRegistration.Done` and `Err`.** A function, title provider or menu item registered through a `Persistent` stopped answering, with nothing said, when iTerm2 refused to register it again after a restart (its name taken by then, say). `Done` closes when a registration will answer no more calls, and `Err` says why: the refusal, or nil after `Unregister`. `Persistent.RegisterRPC`, `RegisterTitleProvider` and `RegisterContextMenuItem` all return it.

### Fixed

- **`Subscribe` refuses `SessionActive` for the per-session notification types.** A keystroke, screen, prompt, custom-escape or location subscription for `"active"` was accepted and never delivered, since iTerm2 names the session by its id in each notification. It is now an error that says to pass an id or `SessionAll`. Types that ignore the session, and variable subscriptions, are unaffected.
- **A running RPC handler is cancelled when iTerm2 goes away.** Its context used to stay live
  until `Unregister`, though nobody was left to take its answer. This covers functions, title
  providers and context-menu items, on a `Conn` and on a `Persistent`; a call that arrives on the
  new connection after a reconnect is served as before.
- **A variable subscription delivers only its own variable.** With two or more on one connection,
  each also received the others' changes, from other variables, sessions and scopes.

## [0.10.0] - 2026-12-11

### Added

- **Floating panes.** `ListSessions` did not return a session in a floating pane, because iTerm2
  keeps it outside the tab's split tree. Such sessions are now in `Tab.FloatingSessions`, back to
  front, and in `Hierarchy.Sessions()`; `Tab.ActiveSession` finds one. `Tab.Sessions` is unchanged.
- `TabGroup.ParentID`, `ParentName`, `ParentColor` and `ParentCollapsed` for a nested tab group.
- `CreateTabOptions.ProfileGUID` and `SplitPaneOptions.ProfileGUID`.
- `ContextMenuItem.Submenu` and `VisibleWhen`.
- The vendored `api.proto` is protocol 1.24, up from 1.19.

## [0.9.0] - 2026-10-05

### Added

- **`RegisterContextMenuItem`: an item in a session's context menu that calls your program.** A
  `ContextMenuItem` is an `RPC` registered in iTerm2's context-menu role, labelled `DisplayName`.
  Map its arguments to variables such as `session.path` to act on the session the menu was
  opened on. On a `Persistent` it is registered again on every new connection.

## [0.8.0] - 2026-10-05

### Added

- **`RegisterTitleProvider`: a session title computed by your program.** A `TitleProvider` is an
  `RPC` registered in iTerm2's session-title role. It appears among the title choices in a
  profile's settings under its `DisplayName`, and a session using it shows the string its handler
  returns; `Defaults` maps its arguments to session variables. A handler that returns
  anything but a string gets an error back rather than a title of JSON. Kept across reconnects on
  a `Persistent`.

## [0.7.0] - 2026-10-05

### Added

- **`RegisterRPC`: functions iTerm2 can call in your program.** A key binding, a trigger or a
  toolbelt page can invoke them by name. An `RPC` names the function and its arguments, and can
  fill arguments from iTerm2 variables (`Defaults`) and set iTerm2's `Timeout`. Its `Handler`
  receives the arguments as JSON; the result goes back as JSON, and an error as the
  `{"reason": …}` exception api.proto asks for. Each function answers only calls naming it,
  since every registration on a connection hears every call. On a `Persistent` the registration
  is a durable subscription, so it is re-registered on every new connection. This is the generic
  role only; status-bar components, session titles and context-menu items come later.

### Fixed

- **Unsubscribing named nothing.** `Subscription.Unsubscribe` rebuilt the request from its type
  and session alone, so stopping a `SubscribeVariableChanges` monitor did not say which variable,
  and stopping an RPC would not have said which function. It now resends the request it
  subscribed with, `subscribe` unset, as iTerm2's Python library does.

## [0.6.0] - 2026-10-04

### Added

- **`RegisterTool`: a web-view panel in iTerm2's toolbelt, typed.** It was reachable only through
  `Conn.Do` with a hand-built `RegisterToolRequest`. A `Tool` with no name, identifier or URL is
  refused before anything is sent; iTerm2 would answer `REQUEST_MALFORMED` without saying which.
- **`Persistent.RegisterTool` keeps the tool across iTerm2 restarts.** iTerm2 forgets a tool
  when it quits, so a `Persistent` registers each of its tools again on every new connection.
  This happens before the `Reconnect` is announced, and without revealing the tool, so a restart
  does not pop the toolbelt open. A tool refused then is reported in the new `Reconnect.ToolErr`.
- `RegisterTool` is not added to the `Client` interface, since that would break code that
  implements it.

## [0.5.0] - 2026-10-04

### Added

- **`Tab.SplitTree()`: how a tab's panes are arranged.** `Tab.Sessions` flattens iTerm2's split
  tree, so which pane sits beside or above which was lost. A `SplitNode` mirrors api.proto's
  `SplitTreeNode`: a pane (`Session`), or a split whose `Children` are side by side (`Vertical`)
  or stacked. It adds no geometry of its own, since each pane's `Frame` is already on its
  `Session`. The tree's panes are the same `*Session` values as `Sessions`, and
  `SplitNode.Panes()` gives them back in the same order.

## [0.4.0] - 2026-10-04

### Added

- **`Persistent` has the typed surface `Conn` has.** `ListSessions`, `CreateTab`, `SendText`,
  `SplitPane`, `Activate`, `CloseSessions`/`CloseTabs`/`CloseWindows`, `GetVariables`,
  `GetStringVariable`, `SetVariables` and `SetStringVariable` each run on whichever connection is
  current, and return `ErrReconnecting` while iTerm2 is away. Before, a program had to go through
  `p.Conn()` on every call, and one that kept the `*Conn` it got talked to a dead connection after
  the first restart.
- A `Session`, `Tab` or `Window` listed through a `Persistent` acts through it, so one held across
  a restart still works.
- `Persistent.SubscribeLayoutChanges`, `SubscribeFocusChanges` and `SubscribeVariableChanges`,
  returning `DurableSubscription`s.
- `Client`, the interface `*Conn` and `*Persistent` both satisfy.

## [0.3.0] - 2026-10-04

### Added

- **`ConnectPersistent`, a connection that survives iTerm2 restarting.** iTerm2 restarts on every
  update, and a `Conn` cannot come back from that. `Persistent` dials again when the connection
  ends, waiting one second and doubling to thirty (`WithReconnectBackoff`). It uses fresh
  credentials each time, and re-makes every subscription on the new connection before announcing
  it.
- `Persistent.Subscribe`, `SubscribeNewSessions` and `SubscribeTerminatedSessions` return a
  `DurableSubscription`, whose channel stays open across reconnects. It closes on `Unsubscribe`,
  on `Close`, or when iTerm2 refuses the subscription on a new connection, with `Err()` saying
  why.
- `Persistent.Reconnects()` reports each reconnect as a `Reconnect` with a running `Count`, the
  `Cause` and the time, sent once the subscriptions are back. Notifications posted while iTerm2
  was away are lost; this is the signal to resynchronise. The channel keeps only the latest, so a
  slow reader sees the count jump rather than blocking the reconnect.
- `ErrReconnecting`, returned by `Persistent.Conn` and `Persistent.Do` while iTerm2 is away. It
  wraps `ErrClosed`.
- `WithReconnectBackoff`, read by `ConnectPersistent` only.

### Known limitation

Tested against the fake over a real unix socket, including the single-use cookie path, not against
a real iTerm2 restarting. That is ROADMAP entry 2a.

## [0.2.0] - 2026-09-28

### Fixed

- **A second `Connect` in a process iTerm2 launched could never succeed.** `DefaultCredentials`
  returned `ITERM2_COOKIE` on every call. iTerm2 issues that cookie single use
  (`iTermWebSocketCookieJar consumeCookie`, checked at `5ed491d`) and forgets every cookie when it
  restarts, so reconnecting presented a spent cookie and got `ErrUnauthorized` every time, without
  ever trying AppleScript. The environment's cookie is now used once per process, and later
  attempts ask iTerm2 for a fresh cookie. A cookie refused on the first attempt (inherited from a
  parent that had already spent it) gets one retry with a fresh cookie, as iTerm2's Python library
  does. A refused *fresh* cookie is not retried, because that would only prompt the user again.
- **`ErrClosed` did not match when iTerm2 quit.** It is documented as what every operation returns
  once the connection is gone, whether through `Close` or because iTerm2 quit. After a drop,
  operations returned only the read error, so `errors.Is(err, ErrClosed)` was false in exactly the
  case it was written for. The error now wraps `ErrClosed` together with the cause.

### Added

- `Conn.Done()`, closed when the connection ends, and `Conn.Err()`, which says why. A program that
  only listens has no request in flight to fail, so before this it could not notice iTerm2 had
  gone. The README has the reconnect loop.

### Changed

- `proto/api.proto` tracks iTerm2 `5ed491d` (2026-09-26). The change is comments only: it
  documents the `"session_note"` property on `GetPropertyRequest` and `SetPropertyRequest`.
- `google.golang.org/protobuf` v1.36.6 → v1.36.12, and `apipb/` regenerated with the matching
  `protoc-gen-go`.

## [0.1.0] - 2026-09-26

First release. A Go client for iTerm2's API, speaking its WebSocket protocol directly.

### Added

- `Connect` over the unix domain socket in iTerm2's support directory, falling back to the legacy
  loopback TCP address when no socket exists, as iTerm2's own Python library does. Honours
  `IT2_SUITE` so a nightly build and a release do not share a support directory.
- Authorisation with a single-use cookie: from `ITERM2_COOKIE` / `ITERM2_KEY` when iTerm2 launched
  the process, otherwise by asking the running iTerm2 over AppleScript.
- `Conn.Do`, which sends any `ClientOriginatedMessage` and returns its response, so the whole
  protocol is reachable without waiting for a typed wrapper.
- The session hierarchy: `ListSessions` returning `Hierarchy`, `Window`, `Tab` and `Session`, with
  panes flattened from `api.proto`'s split tree, tab groups (protocol 1.19), tmux identifiers,
  buried and minimized sessions, and lookups by id.
- `SendText`, `CreateTab`, `SplitPane`, `Activate`, and `CloseSessions` / `CloseTabs` /
  `CloseWindows` with per-target statuses.
- Variables: `GetVariables` and `SetVariables` across the session, tab, window and app scopes,
  with string convenience wrappers that handle the JSON encoding.
- Notifications: `Subscribe` plus named helpers, with each `Subscription` filtering to what it
  asked for, since iTerm2 posts everything down one socket with nothing tying a notification back
  to its request. Notifications are dropped rather than blocking; `Subscription.Dropped` counts
  them.
- `internal/fakeiterm`, a fake iTerm2 on a real unix socket with a real WebSocket upgrade, real
  protobuf and iTerm2's handshake checks — which is what lets the suite run on Linux in CI.
- `UPSTREAM.md`, recording the `api.proto` commit and digest, enforced offline by
  `upstream_test.go` on every CI run, with a network-gated check for whether the pin is current.

### Known limitations

- **The connection layer is not verified against a real iTerm2.** Every test drives the fake.
  `TestLive` covers the real application and is gated on `ITERM2_LIVE=1`; it has never run green,
  because the host this was built on has the Python API switched off and denies Apple Events to
  its shell. `UPSTREAM.md` lists the three specific assumptions that run would settle, and
  `ROADMAP.md` entry 1 tracks it.
- A `Conn` cannot reconnect: the cookie it authorised with is consumed by the handshake. See
  `ROADMAP.md` entry 2.
- The split tree's shape is not exposed, only the flattened pane order. See `ROADMAP.md` entry 3.

[Unreleased]: https://github.com/taumatix/iterm2-go/compare/v0.10.0...HEAD
[0.10.0]: https://github.com/taumatix/iterm2-go/releases/tag/v0.10.0
[0.3.0]: https://github.com/taumatix/iterm2-go/releases/tag/v0.3.0
[0.2.0]: https://github.com/taumatix/iterm2-go/releases/tag/v0.2.0
[0.1.0]: https://github.com/taumatix/iterm2-go/releases/tag/v0.1.0
