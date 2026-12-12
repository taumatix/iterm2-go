## Subscribe

```go include=site_snippets_test.go#newsessions
```

There are helpers for new sessions, terminated sessions, layout changes, focus changes and variable
changes. For anything else, such as screen updates, build the request:

```go include=site_snippets_test.go#subscribe
```

Give a real session id or `iterm2.SessionAll`. After 0.10.0 a keystroke, screen, prompt, custom-escape or
location subscription made with `iterm2.SessionActive` is refused with an error, because notifications
carry real ids and the library matches them against what you asked for. In 0.10.0 and earlier it was
accepted and delivered nothing.

[The reference](/reference/#notification-types) lists every type and the field to read.

## Watch a variable

```go include=site_snippets_test.go#varchanges
```

The check inside the loop matters up to v0.10.0, where every variable subscription receives every
variable's changes. The main branch delivers each only its own; that is not yet released.

## Keep up

A subscription buffers 64 notifications. When your consumer falls behind, further ones are dropped,
so that a slow reader does not stall the rest of the connection. `sub.Dropped()` counts them and
`WithSubscriptionBuffer` changes the size. Duplicate focus notifications are normal.

iTerm2 refuses a second subscription to the same type and session on one connection with
`ALREADY_SUBSCRIBED`. Share one channel inside your program, or open a second `Conn`.

## Stay connected across restarts

iTerm2 restarts on every update, and a `Conn` cannot come back: its cookie was used up and iTerm2
forgets cookies when it quits. `ConnectPersistent` dials again, makes your subscriptions again and
then tells you it did.

```go include=site_snippets_test.go#persistent
```

While iTerm2 is away, calls return `iterm2.ErrReconnecting`, which also matches `iterm2.ErrClosed`.
Retries wait one second, doubling to thirty (`WithReconnectBackoff`). `Reconnects()` holds only the
latest event, so a slow reader sees `Count` jump.

If iTerm2 refuses a subscription on the new connection, for instance because its session did not
come back, that channel closes and `sub.Err()` says why.

Leave the credentials at their default here. `WithCredentials` supplies one cookie, which cannot
authorise a second connection, so reconnecting would fail every time. Later cookies come over
AppleScript, so a program launched by iTerm2 also needs permission to send it Apple Events.

`*Conn` and `*Persistent` both satisfy `iterm2.Client`, so a function can accept either for requests.
Subscriptions are not part of that interface.

## Write the loop yourself

`conn.Done()` is closed when a `Conn` ends and `conn.Err()` says why. Call `Connect` again, subscribe
again, and read the state you care about again.
