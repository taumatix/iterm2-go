## What you need

- macOS with [iTerm2](https://iterm2.com) running. The oldest iTerm2 release that works has not been
  established, so use a current one.
- Go 1.27.1 or newer.

## 1. Enable the API in iTerm2

Turn on **Settings > General > Magic > Enable Python API**. The name says Python, but the setting
controls the socket every API client connects to, in any language.

## 2. Add the library

In an empty directory:

```sh
go mod init example.com/quickstart
go get github.com/taumatix/iterm2-go
```

## 3. Write the program

Save this as `main.go`. It prints the open sessions, then **opens a new tab in your terminal** and
runs `echo` in it.

```go include=examples/quickstart/main.go
```

## 4. Run it

```sh
go mod tidy
go run .
```

The program prints one line per session, with its id and title, then `opened session` and the id of
the new one. A new tab appears showing `hello from Go`.

The first run may raise a permission prompt. The program asks iTerm2 for a one-time cookie over
AppleScript, and macOS may ask whether the app you ran it from may control iTerm2. Allow it. A
program that iTerm2 launched itself finds a cookie in `ITERM2_COOKIE` and does not need to ask.

## If it fails

| The error says | What to check |
|---|---|
| `reports iTerm2 is not running; it may instead be that this process is not permitted to send Apple Events` | iTerm2 is running, and your terminal app is allowed to control it under **System Settings > Privacy & Security > Automation**. |
| `handshake with tcp:localhost:1912 failed` | There was no API socket, so the library tried iTerm2's old TCP port. Enable the API. If you use `IT2_SUITE`, give your program the same value. |
| `iterm2: unauthorized` | iTerm2 refused the cookie. Check the API setting. A cookie you passed with `WithCredentials` works for one connection. |
| `osascript failed` | The text after it is the error from AppleScript. |

These messages come from the library's code. Which one a given iTerm2 setup produces has not been
observed against the application, so treat the second column as the places to look.

Next: [Windows, tabs and panes](/control/).
