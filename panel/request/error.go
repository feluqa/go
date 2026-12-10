package request

import (
	formspkg "go.feluqa.numerimondes.com/forms"
	"net/http"
)

// HTTPError is an error the endpoint layer answers with its status (abort() in Laravel).
type HTTPError struct {
	Status  int            // Status is the HTTP response status.
	Message string         // Message is the human-readable error.
	Body    map[string]any // Body contains additional serialized error details.
}

// Error returns the message the response carries.
func (e *HTTPError) Error() string { return e.Message }

// MCPStatus returns the HTTP status exposed through the MCP error adapter.
func (e *HTTPError) MCPStatus() int { return e.Status }

// MCPMessage returns the message exposed through the MCP error adapter.
func (e *HTTPError) MCPMessage() string { return e.Message }

// MCPBody returns structured error details exposed through the MCP adapter.
func (e *HTTPError) MCPBody() map[string]any { return e.Body }

// NotFound creates a refusal with HTTP status 404.
func NotFound(message string) error { return &HTTPError{Status: http.StatusNotFound, Message: message} }

// Unprocessable creates a refusal with HTTP status 422.
func Unprocessable(message string) error {
	return &HTTPError{Status: http.StatusUnprocessableEntity, Message: message}
}

// Invalid refuses submitted values with field-specific messages.
func Invalid(errs formspkg.ValidationErrors) error {
	return &HTTPError{Status: http.StatusUnprocessableEntity, Message: "The given data was invalid.", Body: map[string]any{"errors": errs}}
}
