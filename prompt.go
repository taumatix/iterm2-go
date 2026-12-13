package iterm2

import (
	"context"

	"google.golang.org/protobuf/proto"

	"github.com/taumatix/iterm2-go/apipb"
)

// PromptState is where a shell prompt stands, as iTerm2 reports it through shell integration.
type PromptState int

const (
	// PromptEditing is a prompt whose command has not been started.
	PromptEditing PromptState = iota
	// PromptRunning is a prompt whose command is running.
	PromptRunning
	// PromptFinished is a prompt whose command has finished.
	PromptFinished
)

// Prompt describes one shell prompt of a session. api.proto says iTerm2 gives this "if possible".
type Prompt struct {
	// ID is iTerm2's unique id for this prompt, to ask for it again later with [Session.Prompt].
	ID string
	// Command is the command typed at the prompt.
	Command string
	// WorkingDirectory is the directory the shell reported for it.
	WorkingDirectory string
	// State is whether the command has started and finished.
	State PromptState
	// ExitStatus is the command's exit status, set only when iTerm2 gave one (api.proto: only for a finished command).
	ExitStatus *uint32
	// Raw is the whole response, for what Prompt does not carry: the cell ranges of the prompt, the command and
	// its output.
	Raw *apipb.GetPromptResponse
}

// Prompt returns information about a shell prompt of this session: its last one when promptID is "", else the one
// with that id. A prompt iTerm2 cannot report is a *StatusError with status
// PROMPT_UNAVAILABLE.
func (s *Session) Prompt(ctx context.Context, promptID string) (Prompt, error) {
	req := &apipb.GetPromptRequest{Session: proto.String(s.ID)}
	if promptID != "" {
		req.UniquePromptId = proto.String(promptID)
	}
	resp, err := s.conn.Do(ctx, &apipb.ClientOriginatedMessage{
		Submessage: &apipb.ClientOriginatedMessage_GetPromptRequest{GetPromptRequest: req},
	})
	if err != nil {
		return Prompt{}, err
	}
	body := resp.GetGetPromptResponse()
	if err := checkStatus("Session.Prompt", body.GetStatus()); err != nil {
		return Prompt{}, err
	}
	p := Prompt{
		ID:               body.GetUniquePromptId(),
		Command:          body.GetCommand(),
		WorkingDirectory: body.GetWorkingDirectory(),
		State:            PromptState(body.GetPromptState()),
		Raw:              body,
	}
	if body.ExitStatus != nil {
		p.ExitStatus = proto.Uint32(body.GetExitStatus())
	}
	return p, nil
}
