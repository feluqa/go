package mcp

import "fmt"

type agentError struct{ message string }

func (e agentError) Error() string        { return e.message }
func (e agentError) AgentMessage() string { return e.message }

// AgentErrorf returns an expected tool refusal whose message may be shown to
// the caller verbatim.
func AgentErrorf(format string, args ...any) error {
	return agentError{message: fmt.Sprintf(format, args...)}
}
