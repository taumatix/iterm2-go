// Command quickstart lists the sessions open in iTerm2, then opens a tab and
// types a command into it.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	iterm2 "github.com/taumatix/iterm2-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	conn, err := iterm2.Connect(ctx, iterm2.WithAdvisoryName("quickstart"))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	h, err := conn.ListSessions(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, s := range h.Sessions() {
		fmt.Printf("%s\t%s\n", s.ID, s.Title)
	}

	tab, err := conn.CreateTab(ctx, iterm2.CreateTabOptions{})
	if err != nil {
		log.Fatal(err)
	}
	if err := conn.SendText(ctx, tab.SessionID, "echo hello from Go\n", false); err != nil {
		log.Fatal(err)
	}
	fmt.Println("opened session", tab.SessionID)
}
