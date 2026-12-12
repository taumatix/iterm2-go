The full API is on [pkg.go.dev](https://pkg.go.dev/github.com/taumatix/iterm2-go). This page is what
you look up while debugging a connection or an error.

## How a connection is made

1. **Credentials.** The default source uses `ITERM2_COOKIE` and `ITERM2_KEY` if iTerm2 set them.
   Otherwise it runs `/usr/bin/osascript` to ask a running iTerm2 for a cookie. The environment's
   cookie is used once per process; if iTerm2 refuses it, `Connect` asks for a fresh one and tries
   once more.
2. **Address.** The unix socket at `~/Library/Application Support/iTerm2/private/socket`. When no
   socket is there, TCP `localhost:1912`, which older iTerm2 releases listened on.
3. **Handshake.** A WebSocket upgrade with the subprotocol `api.iterm2.com`. A cookie works for one
   handshake.

The context given to `Connect` bounds all three. Each later method takes its own context, and
cancelling it abandons that request only. A `Conn` is safe to use from many goroutines. Incoming
messages are limited to 64 MiB.

## Connection options

Pass these to `Connect` or `ConnectPersistent`.

| Option | Default | Effect |
|---|---|---|
| `WithAdvisoryName(name)` | your program's filename in the AppleScript request, `iterm2-go` in the handshake header | Name iTerm2 shows for your program. No newlines. |
| `WithCredentials(cookie, key)` | | Use these values. The cookie authorises one connection. |
| `WithCredentialSource(src)` | `DefaultCredentials` | Called once per connection attempt. Also `EnvCredentials`, `AppleScriptCredentials`, `StaticCredentials`. |
| `WithSocketPath(path)` | `DefaultSocketPath()` | Unix socket to dial. |
| `WithTCPAddress(addr)` | `localhost:1912` | Fallback when the socket is missing. |
| `ForceTCP()` | off | Use TCP even when the socket exists. |
| `WithSubscriptionBuffer(n)` | 64 | Notifications buffered per subscription, at least 1. |
| `WithReconnectBackoff(min, max)` | 1s, 30s | `ConnectPersistent` only. |

## Environment variables

| Variable | Effect |
|---|---|
| `ITERM2_COOKIE`, `ITERM2_KEY` | Credentials iTerm2 gives to processes it launches. |
| `IT2_SUITE` | Name of the support directory holding the socket. Default `iTerm2`. |
| `IT2_APP_PATH` | Which iTerm2 build to ask for a cookie, when several are running. |

## Errors

Match the values with `errors.Is` and the types with `errors.As`.

| Error | Means |
|---|---|
| `ErrUnauthorized` | iTerm2 refused the handshake: the API is off, or the cookie was already used. |
| `ErrClosed` | The connection is gone, after `Close` or because iTerm2 dropped it. After a drop the error also carries the cause. |
| `ErrReconnecting` | A `Persistent` is between connections. Also matches `ErrClosed`. |
| `ErrNoCredentials` | `EnvCredentials` found neither variable. |
| `*APIError` | iTerm2 could not parse the request or sent something unreadable, or the library refused the arguments before sending, such as an empty session id. |
| `*StatusError` | iTerm2 understood the request and declined it. |

`StatusError.Op` is the operation, for instance `SendText` or `CloseSessions <id>`. `Status` is the
name from `api.proto`, such as `SESSION_NOT_FOUND`, and `Code` is its number. With `Conn.Do`, an
`*APIError` is returned for you but the per-request status is not checked.

`errors.Is(err, ErrNotSupported)` is true for a `*StatusError` whose status is `UNRECOGNIZED_NAME`: a property request for a name the running iTerm2 does not know, such as a session note on a version that predates it. Before the release after 0.10.0 nothing returned it.

## Notification types

Pass the type, prefixed `apipb.NotificationType_`, to `Subscribe`, and read the matching getter on
the `*apipb.Notification`.

| Type | Getter | Session filter |
|---|---|---|
| `NOTIFY_ON_NEW_SESSION` | `GetNewSessionNotification` | no |
| `NOTIFY_ON_TERMINATE_SESSION` | `GetTerminateSessionNotification` | no |
| `NOTIFY_ON_LAYOUT_CHANGE` | `GetLayoutChangedNotification` | no |
| `NOTIFY_ON_FOCUS_CHANGE` | `GetFocusChangedNotification` | no |
| `NOTIFY_ON_VARIABLE_CHANGE` | `GetVariableChangedNotification` | no |
| `NOTIFY_ON_KEYSTROKE` | `GetKeystrokeNotification` | yes |
| `NOTIFY_ON_SCREEN_UPDATE` | `GetScreenUpdateNotification` | yes |
| `NOTIFY_ON_PROMPT` | `GetPromptNotification` | yes |
| `NOTIFY_ON_CUSTOM_ESCAPE_SEQUENCE` | `GetCustomEscapeSequenceNotification` | yes |
| `NOTIFY_ON_LOCATION_CHANGE` (deprecated by iTerm2) | `GetLocationChangeNotification` | yes |
| `NOTIFY_ON_SERVER_ORIGINATED_RPC` | `GetServerOriginatedRpcNotification` | no |
| `NOTIFY_ON_BROADCAST_CHANGE` | `GetBroadcastDomainsChanged` | no |
| `NOTIFY_ON_PROFILE_CHANGE` | `GetProfileChangedNotification` | no |

`KEYSTROKE_FILTER` posts nothing, so `Subscribe` rejects it; send it with `Conn.Do`.
