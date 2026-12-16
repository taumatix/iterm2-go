# Upstream

This library speaks iTerm2's API, and the wire format is iTerm2's to change. `proto/api.proto`
is a byte-identical copy of iTerm2's own file, and `apipb/` is generated from it. This file
says which version it was copied from and when that was last checked, so you can judge how
current the port is before depending on it.

The block below is the source of truth. `upstream_test.go` parses it and fails if the checked-in
proto stops matching the recorded digest, so the pin cannot drift from the file it describes
without CI noticing.

```yaml
- name: iterm2-api-proto
  kind: github-file
  repo: gnachman/iTerm2
  path: proto/api.proto
  sha: e1adbdf8d303926e15d523dc828aa47f36a38648
  sha256: 27bcda02719d358d24e5472f5d48529d2ae604e548f6e8d8faee0bbeea86060e
  upstream_date: 2026-12-16
  checked: 2026-12-16
  note: >-
    the protocol definition. Copied verbatim from this commit on 2026-12-16 (first copied 2026-12-11).
    The only change since eb1658e3 (2026-12-03) is a new `StatusBarComponentResponse.Status` value,
    `NOT_VISIBLE = 4`.
    Carries protocol 1.24: floating panes (1.21), context-menu submenus and
    visible_when (1.23), parent tab groups (1.24), and profile_guid on
    CreateTabRequest and SplitPaneRequest. Nothing in this repo may edit the
    file: buf.gen.yaml injects the go_package option instead, so the copy stays
    diffable.

- name: iterm2-app
  kind: macos-app
  minimum: "3.5.0"
  checked: 2026-11-26
  hold: >-
    2026-11-26 re-check of iterm2.com/downloads: current iTerm2 is still 3.7.9 (2026-11-20);
    the release notes still do not say when the Python API was introduced.
    2026-11-23 check of iterm2.com release notes: current iTerm2 is 3.7.9 (2026-11-20).
    The pages fetched did not state which release introduced the Python API or the
    API features this library needs, so the 3.5.0 minimum stays unverified.
    Nested tab groups (parent_group_id) appear in 3.7.5, not needed by this library.
    not verified against a running iTerm2 by any automated run yet. The socket path,
    the handshake headers and the AppleScript cookie exchange were written from
    iTerm2's source and api.proto, and are exercised only against
    internal/fakeiterm. TestLive covers the real app and is gated on ITERM2_LIVE=1;
    it has not been run green, because this host has the Python API switched off and
    its shell is denied Apple Events. See ROADMAP.md.
```

## What is and is not verified

Verified on 2026-12-11. `proto/api.proto` was copied from upstream at the pinned commit, the
newest one touching it at that date, and hashes to
`0720ee384709e9c641f412320295f9243841e62b0af9cf3f83d9282a0133a77e`.

Not verified: that this library talks to iTerm2 at all. Every test drives
`internal/fakeiterm`, which implements the protocol as read from `api.proto` and iTerm2's source —
a real unix socket, a real WebSocket upgrade, real protobuf, and the same header checks iTerm2
makes. That proves the client is self-consistent and catches framing, id-matching and
notification-routing faults. It cannot prove iTerm2 agrees, because the expectations on both sides
were written by the same author from the same documents.

`TestLive` would close that gap, and it has never run green. This host has Enable Python API
switched off (no socket at `~/Library/Application Support/iTerm2/private/socket`) and its shell
is denied Apple Events (`osascript` reports iTerm2 not running, and `System Events` fails with `-10810`, while iTerm2 is
plainly running). Both need a human at the machine. Until then, treat the connection layer as
unverified against the real application, and read `ROADMAP.md` entry 1.

Three specific guesses would be settled by that run, and are called out where they are made:

- `NewTab.TabID` renders `CreateTabResponse.tab_id`, an `int32`, as a decimal string, on the
  assumption that it names the same tab as `ListSessionsResponse.Tab.tab_id`, a `string`.
  `TestLive` asserts the created tab is findable by that id.
- `application "iTerm2"` is the AppleScript target for the cookie request, though the bundle on
  this host is `/Applications/iTerm.app`.
- `x-iterm2-library-version: go 0.1` is assumed not to be version-gated, since iTerm2 publishes a
  minimum for `python` only.

## Checking for drift

    go test -run TestUpstream ./...                      # offline: the pin matches the vendored file
    CHECK_UPSTREAM_DRIFT=1 go test -run TestUpstream ./...  # also asks GitHub whether the pin is current

Regenerating `apipb/` after the proto moves needs [buf](https://buf.build):

    buf generate

`buf.yaml` turns lint and breaking-change checks off for `proto/`: the file is upstream's, so a
lint failure there would be a complaint about someone else's style, and a breaking-change failure
would fire every time iTerm2 adds a field — which is the event the drift check exists to report,
in a form that says what changed.
