// Package tools defines the complete tool surface. No free-form command is accepted.
package tools

import (
	"context"
	"encoding/json"
	"regexp"
	"strconv"

	"renderbus-mcp/internal/cliadapter"
)

type Object = map[string]any
type Service struct {
	Run func(context.Context, []string) ([]byte, int)
}
type Definition struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Input       Object `json:"inputSchema"`
	Annotations Object `json:"annotations"`
}
type spec struct {
	name, description string
	keys              []string
}

var catalog = []spec{
	{"rft_version", "Read the installed rft CLI version.", nil},
	{"rft_task_list", "List cloud render tasks visible to the active rft account.", []string{"limit", "offset"}},
	{"rft_task_get", "Fetch status and frame counters for one cloud render task.", []string{"task_id"}},
	{"rft_task_frames", "List frame numbers and states for one cloud task.", []string{"task_id", "limit"}},
	{"rft_job_list", "List local daemon jobs and progress.", []string{"limit"}},
	{"rft_job_get", "Fetch one local job's state and progress.", []string{"job_id"}},
}

const jobPattern = `^job_[0-7][0-9A-HJKMNP-TV-Z]{25}$`

var jobID = regexp.MustCompile(jobPattern)
var decimal = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)

func Definitions() []Definition {
	props := Object{
		"task_id": Object{"type": "string", "pattern": decimal.String(), "description": "Positive decimal task ID, up to signed int64. Pass as a string."},
		"job_id":  Object{"type": "string", "pattern": jobPattern, "description": "job_ followed by a 26-character uppercase ULID."},
		"limit":   Object{"type": "integer", "minimum": 1, "maximum": 100, "default": 20},
		"offset":  Object{"type": "integer", "minimum": 0, "maximum": 1000000, "default": 0},
	}
	var defs []Definition
	for _, s := range catalog {
		fields := Object{}
		schema := Object{"type": "object", "properties": fields, "additionalProperties": false}
		for _, k := range s.keys {
			fields[k] = props[k]
			if k == "task_id" || k == "job_id" {
				schema["required"] = []string{k}
			}
		}
		defs = append(defs, Definition{s.name, s.description, schema, Object{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": s.name != "rft_version"}})
	}
	return defs
}

type call struct {
	Name      string                     `json:"name"`
	Arguments map[string]json.RawMessage `json:"arguments"`
}

func number(raw json.RawMessage, fallback, min, max int) (int, bool) {
	if raw == nil {
		return fallback, true
	}
	n, err := strconv.Atoi(string(raw))
	return n, err == nil && n >= min && n <= max
}
func validTask(id string) bool {
	if !decimal.MatchString(id) {
		return false
	}
	_, err := strconv.ParseInt(id, 10, 64)
	return err == nil
}
func (c call) arguments() ([]string, int, bool) {
	var allowed map[string]bool
	for _, s := range catalog {
		if c.Name == s.name {
			allowed = map[string]bool{}
			for _, key := range s.keys {
				allowed[key] = true
			}
			break
		}
	}
	if allowed == nil {
		return nil, 0, false
	}
	for key := range c.Arguments {
		if !allowed[key] {
			return nil, 0, false
		}
	}
	var id string
	if allowed["task_id"] && (json.Unmarshal(c.Arguments["task_id"], &id) != nil || !validTask(id)) {
		return nil, 0, false
	}
	if allowed["job_id"] && (json.Unmarshal(c.Arguments["job_id"], &id) != nil || !jobID.MatchString(id)) {
		return nil, 0, false
	}
	limit, ok := number(c.Arguments["limit"], 20, 1, 100)
	if !ok {
		return nil, 0, false
	}
	offset, ok := number(c.Arguments["offset"], 0, 0, 1000000)
	if !ok {
		return nil, 0, false
	}
	var args []string
	switch c.Name {
	case "rft_version":
		args = []string{"version"}
	case "rft_task_list":
		args = []string{"task", "list", "--limit", strconv.Itoa(limit), "--offset", strconv.Itoa(offset)}
	case "rft_task_get":
		args = []string{"task", "get", id}
	case "rft_task_frames":
		args = []string{"task", "frames", "--task-id", id, "--limit", strconv.Itoa(limit)}
	case "rft_job_list":
		args = []string{"job", "list", "--limit", strconv.Itoa(limit)}
	case "rft_job_get":
		args = []string{"job", "get", id}
	default:
		return nil, 0, false
	}
	return append(args, "--json"), limit, true
}

// Call returns false only for an invalid tool invocation (JSON-RPC invalid params).
func (s Service) Call(ctx context.Context, params json.RawMessage) (Object, bool) {
	var c call
	var fields map[string]json.RawMessage
	if json.Unmarshal(params, &fields) != nil || json.Unmarshal(params, &c) != nil || string(fields["arguments"]) == "null" {
		return nil, false
	}
	argv, limit, ok := c.arguments()
	if !ok {
		return nil, false
	}
	b, exit := s.Run(ctx, argv)
	if ctx.Err() != nil {
		return failure("TIMEOUT"), true
	}
	var env struct {
		OK    *bool           `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	decoded := json.Unmarshal(b, &env) == nil
	if exit != 0 || (decoded && env.OK != nil && !*env.OK) {
		code := map[int]string{cliadapter.Missing: "CLI_NOT_CONFIGURED", cliadapter.TooLarge: "OUTPUT_LIMIT", cliadapter.Stopped: "TIMEOUT", 2: "CLI_USAGE", 3: "LOGIN_REQUIRED", 4: "PERMISSION_DENIED", 5: "NOT_FOUND", 6: "CONFLICT", 7: "REQUEST_REJECTED", 8: "UNAVAILABLE", 10: "CANCELED"}[exit]
		switch env.Error.Code {
		case "E_DAEMON_UNREACHABLE", "E_UNAUTHENTICATED", "E_PERMISSION_DENIED", "E_TIMEOUT", "E_NOT_FOUND":
			code = env.Error.Code
		}
		if code == "" {
			code = "CLI_FAILED"
		}
		return failure(code), true
	}
	if !decoded || env.OK == nil {
		return failure("INCOMPATIBLE_RESPONSE"), true
	}
	result, ok := project(c.Name, env.Data, limit)
	if !ok {
		return failure("INCOMPATIBLE_RESPONSE"), true
	}
	return result, true
}
func failure(code string) Object {
	hints := map[string]string{
		"CLI_NOT_CONFIGURED":   "Set --rft or RFT_CLI_PATH to a trusted absolute rft executable path.",
		"E_DAEMON_UNREACHABLE": "Check the local daemon outside MCP.",
		"LOGIN_REQUIRED":       "Sign in using the local CLI outside MCP.",
		"E_UNAUTHENTICATED":    "Sign in using the local CLI outside MCP.",
	}
	return Object{"error": code, "hint": hints[code]}
}
