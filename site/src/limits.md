## Not tested against iTerm2

The test suite runs a stand-in iTerm2 on a real unix socket, with a real WebSocket upgrade, protocol
buffer messages and the handshake checks read from iTerm2's source. The same author wrote both sides
from the same documents. A test for the real application, `TestLive`, exists and has never passed a
run.

These are assumptions such a run would settle:

- The tab id `CreateTab` returns names the same tab as the ids in `ListSessions`.
- `application "iTerm2"` is the right AppleScript target for the cookie request.
- iTerm2 accepts the library version the client reports.
- iTerm2 matches a call to your function on its name and argument names.

Reconnecting has not been tried against a real restart either. In particular, it is unknown whether
restored sessions keep their ids. If they do not, a `Session` you held answers `SESSION_NOT_FOUND`
and a per-session subscription closes with an error; list again after a `Reconnect`.

If you try the library against your iTerm2, an
[issue](https://github.com/taumatix/iterm2-go/issues) saying what worked or failed is useful. In a
clone of the repository, this runs the live test, which opens and closes tabs:

```sh
ITERM2_LIVE=1 go test -run TestLive -v ./...
```

## Known gaps

- Every variable subscription on a connection receives every variable change.
  [Check the identifier and name](/events/#watch-a-variable).
- A `Subscribe` with `iterm2.SessionActive` delivers nothing.
- On a `Persistent`, if iTerm2 refuses to register a function, title or menu item again after a
  restart, it stops answering and `RPCRegistration` gives you no error to read.
- No typed methods for profiles, screen contents, prompts, transactions, saved arrangements, the
  main menu or session notes. Use [`Conn.Do`](/control/#anything-else-in-the-api).
- No typed status-bar components.
- `SplitPane` works on one session; it cannot split a whole column of the split tree.

## Newer protocol fields

The library carries iTerm2's protocol at version 1.19. iTerm2 has since added floating panes
(`floating_panes`, 1.21) and context-menu `submenu` and `visible_when` (1.23). The library does not
have those fields, and a session in a floating pane is outside the tab's split tree, so
`ListSessions` does not return it.

## Versioning

Releases follow [semantic versioning](https://semver.org) and are below 1.0, so a minor release may
change the API. Read the
[changelog](https://github.com/taumatix/iterm2-go/blob/main/CHANGELOG.md) before upgrading. New typed
methods are added to `Conn` and `Persistent` and left out of the `Client` interface, so your own
implementations of `Client` keep compiling. `apipb` is generated from iTerm2's file and changes when
iTerm2 changes it.

## Upstream pin

`proto/api.proto` is a byte-for-byte copy of iTerm2's file at a commit recorded in
[UPSTREAM.md](https://github.com/taumatix/iterm2-go/blob/main/UPSTREAM.md), and a test fails if the
two stop matching the recorded digest.

## Licence

[GPL-2.0-or-later](https://github.com/taumatix/iterm2-go/blob/main/LICENSE). The protocol definition
is copied from iTerm2, which is GPL, so a more permissive licence is not available to this library.
