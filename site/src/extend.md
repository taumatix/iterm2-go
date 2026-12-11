Your program can add things to iTerm2. They work while the program is running and connected.

## A function iTerm2 can call

A registered function can be invoked by name, such as `greet(who: "you")`, from a key binding, a
trigger or a toolbelt page.

```go include=site_snippets_test.go#rpc
```

Arguments arrive as JSON and the returned value is sent back as JSON. Each call runs in its own
goroutine, so guard shared state. The handler's context is cancelled by `Unregister`, which also
waits for running handlers. After 0.10.0 it is cancelled when the connection the call came on drops;
in 0.10.0 and earlier a dropped connection does not cancel it. Set `RPC.Timeout` to change how
long iTerm2 waits. A reply that cannot be sent is not reported to your program.

## A session title

A title provider appears among the title choices in a profile's settings under its `DisplayName`.
A session using it shows the string your handler returns.

```go include=site_snippets_test.go#title
```

`Defaults` connects an argument to a variable. iTerm2 describes calling the provider again when that
variable changes, which this library's tests cannot show.

## A context-menu item

```go include=site_snippets_test.go#contextmenu
```

`Defaults` is how the handler learns which session the menu was opened on. iTerm2 does not display
the returned value.

## A toolbelt panel

Serve a page from your program and register its URL.

```go include=site_snippets_test.go#tool
```

The program must keep running for the page to load. `Reveal` does not open a hidden toolbelt.
Registering the same `Identifier` again replaces the tool.

## Survive a restart

iTerm2 forgets all of these when it quits. Register them on a
[`Persistent`](/events/#stay-connected-across-restarts) and they are registered again on each new
connection. A toolbelt panel comes back without being revealed, and a refusal is reported in
`Reconnect.ToolErr`. A refused function, title or menu item
[is not reported](/limits/#known-gaps).
