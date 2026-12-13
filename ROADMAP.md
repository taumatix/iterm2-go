# Roadmap

Ordered by how much each entry limits real use. The top is the next thing worth doing unless
there is a reason to say otherwise.

## 1. Run `TestLive` green against a real iTerm2

Nothing in this library has ever talked to iTerm2. The suite drives `internal/fakeiterm`, whose
expectations were written from `api.proto` and iTerm2's source by the same author as the client —
so it shows self-consistency only. `TestLive` exists and is written; it has never run.

It is blocked on two things a human at the machine must do:

- **Enable the API** in Settings → General → Magic → Enable Python API. There is no socket at
  `~/Library/Application Support/iTerm2/private/socket` without it.
- **Grant Apple Events permission** to whatever shell runs the test. On the host this was built
  on, `osascript` reports iTerm2 not running while it plainly is, and `System Events` fails with
  `-10810` — the signature of a denied Apple Event.

Three guesses are waiting on that run, each marked where it is made:

- `NewTab.TabID` renders `CreateTabResponse.tab_id` (`int32`) as a decimal string on the
  assumption it names the same tab as `ListSessionsResponse.Tab.tab_id` (`string`). `TestLive`
  asserts the created tab is findable by that id.
- `application "iTerm2"` is the AppleScript target for the cookie request, though the bundle is
  `/Applications/iTerm.app`. If that name is wrong, `Connect` cannot authorise at all outside a
  process iTerm2 launched.
- `x-iterm2-library-version: go 0.1` is assumed not to be version-gated, since iTerm2 publishes a
  minimum for `python` only.

Until this is done, the README and `UPSTREAM.md` both say the connection layer is unverified, and
they should keep saying it.

## 2. A `Session` keeps a session id that a restart may have changed

v0.4.0 lets a `Session` listed through a `Persistent` act after a reconnect, but it still names
the session by the id it was listed with. If iTerm2 restores sessions under new ids after a
restart (entry 2a asks), every held `Session` answers `SESSION_NOT_FOUND` and the caller must
list again on `Reconnects()`. Once entry 1 has the answer: either say so on `Session`, or have
`Persistent` re-resolve ids on reconnect (by tmux id or a tagged variable).

## 2a. Reconnecting has only been tested against the fake

The cookie behaviour v0.2.0 relies on is read from iTerm2's source at `5ed491d`
(`iTermWebSocketCookieJar`, `iTermAPIScriptLauncher`), and the fake reproduces it. No real iTerm2
has been restarted under a connected `Conn` or a `Persistent`. Three things need a real one. Does
the socket's read error surface promptly when iTerm2 quits, or only at the next write? Does
AppleScript cookie minting succeed in a process iTerm2 launched, which may not hold Apple Events
permission of its own? And does a per-session subscription survive a restart, which depends on
whether iTerm2 restores sessions under their old ids? If it does not, a `DurableSubscription` for
one session closes with `Err()` after every restart. Fold this into entry 1's live run.

## 3. Split a pane relative to the tree

v0.5.0 exposes the split tree read-only. `SplitPane` acts on one session (with `Before` and a
direction), so "split the right-hand column" means the caller picking a pane in it. Whether a
helper on `SplitNode` is worth having should wait for a real use. Also worth knowing from a real
iTerm2 (entry 1): whether a single-pane tab's root really is a split node holding one pane, which
the fake assumes.

## 4. Typed wrappers for the requests `Conn.Do` currently carries

**Done, against the fake only (a real iTerm2 is entry 1):** `Session.Restart`, `Inject`, `Session.PromptIDs`, `ReorderTabs`, `ColorPresets`, `ColorPreset`, `InvokeFunction`, `BroadcastDomains`, `SetBroadcastDomains`, `Session.Screenshot`, `Session.Selection`, `SetSelection`, `Preference`, `SetPreference`, `DefaultProfile`, `SetDefaultProfile`, `TmuxConnections`, `TmuxCommand`, `SetTmuxWindowVisible`, `CreateTmuxWindow`, `Session.OpenStatusBarPopover`, `FocusState`, profiles (`ListProfiles`, `Session.ProfileProperties`,
`SetProfileProperties`), prompts (`Session.Prompt`), transactions (`Transaction`), main-menu items (`SelectMenuItem`,
`MenuItemState`), saved arrangements, screen text (`ScreenText`, `TrailingText`; styles and cell offsets are not typed),
session notes, and every server-originated RPC role (`RegisterRPC`, `RegisterTitleProvider`,
`RegisterContextMenuItem`, `RegisterStatusBarComponent` with descriptions, exemplar, cadence, identifier, knobs, icons and
HTML).

**Still reached only through `Conn.Do`.** Found on 2026-12-13 by taking each request in `ClientOriginatedMessage` and
searching the Go sources for it: only `SetTabLayoutRequest` is left. The search is by name, so a request typed under another
name would show here wrongly; check before building.

`SetTabLayoutRequest` is not a thin wrapper, which is why it is last. `api.proto` says the tree it carries "must exactly match
the actual tree structure, including the `vertical` setting. Only the grid_sizes may change", and that they "must still add up
to the same value in every dimension". `SplitNode` keeps the tree's shape and each pane's `Session` (which holds its
`GridSize`), but not the raw message, so a call has to read the tab again and send that tree back with the changed sizes. A
shape worth trying: `Tab.SetPaneSizes(ctx, map[sessionID]Size)`, which reads the tab, replaces those panes' grid sizes and
sends the result, and returns the `WRONG_TREE` status (the tab changed between the read and the write) for the caller to
retry. Not established from the proto: how a split's own size is derived from its children's, which a write must get right to
avoid `INVALID_SIZE`, and what iTerm2 does with a tree that carries sizes for only some panes. Both need entry 1's real run, so
this waits for it.

New methods go on `Conn` and `Persistent` but not on the `Client` interface: adding a method to an
exported interface breaks anyone who implements it. Whether `Client` should grow at a major
version, or be complemented by smaller interfaces, is open.

What `api.proto` leaves unsaid, for entry 1's real run: whether a real iTerm2 accepts a partial object for
`"session_note"`; how a status-bar knob's chosen value reaches the handler, and the unit of `UpdateCadence` (sent as
seconds); what image formats a status-bar icon may use; whether a save over an existing arrangement name replaces it;
what the menu-item identifiers are; what a reconnect does to an open transaction; and whether iTerm2 matches an RPC
call on name plus argument names, with every default filled.

## 5. Track protocol additions rather than noticing them

`upstream_test.go` reports that `api.proto` has moved, which is the alarm. It does not say what
changed, so the answer to "does this matter" is still a manual diff. A check that named added
messages, fields and enum values would turn each protocol bump into a roadmap entry instead of an
investigation.

## 6. A floating pane cannot be told apart in a few calls

Since protocol 1.24, a floating pane is listed in `Tab.FloatingSessions`. Not established: what
iTerm2 answers when `SplitPane` is given a floating session, and whether a layout subscription
fires when a pane starts or stops floating. Both need entry 1's real run.

## Done

- **v0.7.0**: `RegisterRPC` (generic role), durable on `Persistent`. Fixed unsubscribe requests
  that dropped their arguments.

- **v0.6.0**: `RegisterTool`, typed, and kept across iTerm2 restarts by `Persistent`.

- **v0.5.0**: `Tab.SplitTree()` and `SplitNode`, mirroring api.proto's tree, with no invented
  geometry.

- **v0.4.0**: `Persistent` gained `Conn`'s typed surface and the `Client` interface both satisfy;
  sessions it lists act through it. `iterm2-claude-bridge` can drop its own `Link` (its roadmap).

- **v0.3.0**: the second half of reconnection. `ConnectPersistent` redials with backoff,
  re-makes `DurableSubscription`s on each new connection, and reports a `Reconnect` once they are
  back.
- **v0.2.0**: the first half of reconnection. `Conn.Done`/`Conn.Err`; `DefaultCredentials` spends
  the environment's cookie once and then asks over AppleScript; a refused environment cookie gets
  one fresh retry; `ErrClosed` now matches a drop from iTerm2's side, as it was documented to.

- **v0.1.0** — transport (unix socket and the legacy TCP fallback, handshake, cookie exchange over
  AppleScript), `Conn.Do` for the whole protocol, the session hierarchy, sending text, creating
  tabs and splits, closing, variables, notifications with per-subscription filtering. Tested
  against a fake iTerm2 over a real socket; `proto/api.proto` pinned and digest-checked.
