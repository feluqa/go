package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"

	"go.laravel.com/web"
)

var mcpVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

const mcpInstructions = `A Feluqa panel, acting as the signed-in user with exactly their permissions.
Start with ` + "`search`" + ` to list pages and what each offers; ` + "`search`" + ` with a page (and its params)
for a record page. Read rows with ` + "`query`" + `, then run actions and forms with ` + "`execute`" + `.`

// mcpHostInstructions are the default with NoPanelTools: the panel tools
// are not served, so the guide to them would mislead.
const mcpHostInstructions = `A Feluqa panel, acting as the signed-in user with exactly their permissions. ` +
	`Use the tools listed; each says what it does.`

// instructions are what initialize tells the agent.
func (s *Server) instructions() string {
	switch {
	case s.config.Instructions != "":
		return s.config.Instructions
	case s.config.NoPanelTools:
		return mcpHostInstructions
	}

	return mcpInstructions
}

func rpcError(id any, code int, message string, status int) *web.Response {
	return web.JSON(rpcErrorBody(id, code, message)).WithStatus(status)
}

func rpcErrorBody(id any, code int, message string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": message}}
}

// serveRPC is streamable HTTP, stateless: one JSON-RPC message or a batch,
// answered as JSON; notifications and client responses alone get 202.
func (s *Server) serveRPC(r *web.Request, raw []byte) *web.Response {
	var parsed any
	if json.Unmarshal(raw, &parsed) != nil {
		return rpcError(nil, -32700, "Invalid JSON-RPC request.", http.StatusOK)
	}
	batch, isBatch := parsed.([]any)
	if !isBatch {
		answer := s.rpcMessage(r, parsed)
		if answer == nil {
			return web.NoContent().WithStatus(http.StatusAccepted)
		}

		return web.JSON(answer)
	}
	if len(batch) == 0 {
		return rpcError(nil, -32600, "Invalid JSON-RPC request.", http.StatusOK)
	}
	answers := []any{}
	for _, message := range batch {
		if answer := s.rpcMessage(r, message); answer != nil {
			answers = append(answers, answer)
		}
	}
	if len(answers) == 0 {
		return web.NoContent().WithStatus(http.StatusAccepted)
	}

	return web.JSON(answers)
}

func (s *Server) rpcMessage(r *web.Request, raw any) map[string]any {
	message, ok := raw.(map[string]any)
	if !ok || message["jsonrpc"] != "2.0" {
		return rpcErrorBody(nil, -32600, "Invalid JSON-RPC request.")
	}
	method, ok := message["method"].(string)
	if !ok {
		_, hasID := message["id"]
		_, hasResult := message["result"]
		_, hasError := message["error"]
		if hasID && (hasResult || hasError) {
			return nil
		}

		return rpcErrorBody(nil, -32600, "Invalid JSON-RPC request.")
	}
	id, hasID := message["id"]
	if !hasID {
		return nil
	}
	params := bag(message["params"])
	result := func(v any) map[string]any { return map[string]any{"jsonrpc": "2.0", "id": id, "result": v} }
	switch method {
	case "initialize":
		version := mcpVersions[0]
		if asked, ok := params["protocolVersion"].(string); ok && slices.Contains(mcpVersions, asked) {
			version = asked
		}

		return result(map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "Feluqa Host", "version": "1.0.0"},
			"instructions":    s.instructions(),
		})
	case "ping":
		return result(map[string]any{})
	case "tools/list":
		return result(map[string]any{"tools": s.list(r)})
	case "tools/call":
		name, _ := params["name"].(string)
		value, found, err := s.call(r, name, bag(params["arguments"]))
		if !found {
			return rpcErrorBody(id, -32602, fmt.Sprintf("Unknown tool %q.", name))
		}

		return result(s.answer(value, err))
	}

	return rpcErrorBody(id, -32601, fmt.Sprintf("Method %q not found.", method))
}

// list is the tools a caller sees: the panel's, then the host's; a read-only
// caller sees only those that change nothing.
func (s *Server) list(r *web.Request) []any {
	ro := readOnly(r)
	var out []any
	var panel []any
	if !s.config.NoPanelTools {
		panel = s.tools().List()
	}
	for _, tool := range panel {
		if name, _ := bag(tool)["name"].(string); ro && name == "execute" {
			continue
		}
		out = append(out, tool)
	}
	for _, tool := range s.config.Tools {
		if ro && !tool.ReadOnly {
			continue
		}
		schema := tool.InputSchema
		if schema == nil {
			schema = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		out = append(out, map[string]any{
			"name": tool.Name, "description": tool.Description, "inputSchema": schema,
			"annotations": map[string]any{"readOnlyHint": tool.ReadOnly},
		})
	}

	return out
}

// call runs a panel or host tool; a read-only caller is refused the ones
// that change data.
func (s *Server) call(r *web.Request, name string, args map[string]any) (any, bool, error) {
	for _, tool := range s.config.Tools {
		if tool.Name != name {
			continue
		}
		if readOnly(r) && !tool.ReadOnly {
			return nil, true, readOnlyRefusal{name}
		}
		value, err := tool.Call(r, args)

		return value, true, err
	}
	if s.config.NoPanelTools {
		return nil, false, nil
	}
	if readOnly(r) && name == "execute" {
		return nil, true, readOnlyRefusal{name}
	}

	return s.tools().Call(r, name, args)
}

// answer turns outcomes an agent can act on into tool errors with a readable
// message; anything else (and any 5xx) is reported and answered generically.
func (s *Server) answer(value any, err error) map[string]any {
	text := func(v any) map[string]any {
		raw, _ := json.Marshal(v)

		return map[string]any{"content": []any{map[string]any{"type": "text", "text": string(raw)}}}
	}
	fail := func(message string, extra map[string]any) map[string]any {
		body := map[string]any{"message": message}
		for k, v := range extra {
			body[k] = v
		}
		out := text(body)
		out["isError"] = true

		return out
	}
	if err == nil {
		return text(value)
	}
	var message Message
	if errors.As(err, &message) {
		return fail(message.AgentMessage(), nil)
	}
	var httpErr HTTPFailure
	if !errors.As(err, &httpErr) || httpErr.MCPStatus() >= 500 {
		s.report(err)

		return fail("Server error; see the application log.", nil)
	}
	switch {
	case httpErr.MCPStatus() == 422 && httpErr.MCPBody()["errors"] != nil:
		return fail("Validation failed; nothing was run.", map[string]any{"errors": httpErr.MCPBody()["errors"]})
	case httpErr.MCPStatus() == 401:
		return fail("Unauthenticated.", nil)
	case httpErr.MCPStatus() == 403:
		return fail("Forbidden: "+or(httpErr.MCPMessage(), "This action is unauthorized."), nil)
	}

	return fail(or(httpErr.MCPMessage(), fmt.Sprintf("HTTP %d", httpErr.MCPStatus())), nil)
}

func or(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

func bag(value any) map[string]any {
	if m, ok := value.(map[string]any); ok {
		return m
	}

	return map[string]any{}
}

func isNil(u any) bool {
	if u == nil {
		return true
	}
	v := reflect.ValueOf(u)

	return (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface || v.Kind() == reflect.Map) && v.IsNil()
}
