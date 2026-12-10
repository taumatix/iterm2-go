## What it is for

[iTerm2](https://iterm2.com) has an API for controlling the terminal, and its own
[scripting library](https://iterm2.com/python-api/) for it is written in Python. If your tool is a Go
program, iterm2-go speaks the same protocol directly: protocol buffers over a WebSocket on a local
unix socket. You ship one binary, and your users enable one setting in iTerm2.

Use it for a command that lays out a project's panes, a daemon that watches sessions, or a panel in
iTerm2's toolbelt backed by your program.

This opens a tab, splits it, and starts a command in each pane:

```go include=site_snippets_test.go#front
```

[Getting started](/getting-started/) takes you from an empty directory to a running program.

## Before you depend on it

**No automated test has connected this library to a real iTerm2.** The tests drive a stand-in written
from iTerm2's protocol definition and source, so they show the client agrees with that reading of
iTerm2, and nothing more. [Limits and stability](/limits/) lists what a real run would settle.

The licence is GPL-2.0-or-later, because the protocol definition is copied from iTerm2. Linking the
library into your program brings the GPL's obligations with it.

## What it does not do

- It controls iTerm2 only, and the default way of authorising a connection needs macOS.
- Profiles, screen contents, transactions and the main menu have no typed methods. You reach them by
  [sending the protocol message yourself](/control/#anything-else-in-the-api).
- It cannot register status-bar components through a typed method.
- It does not have the floating-pane and context-submenu fields that newer iTerm2 releases added to
  the protocol.

## Guides

- [Windows, tabs and panes](/control/): list, create, split, type, close, variables, screen contents.
- [Notifications and reconnecting](/events/): react to changes and survive an iTerm2 restart.
- [Add to iTerm2](/extend/): functions for key bindings and triggers, titles, menu items, panels.
