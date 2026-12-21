// Package server implements the newline-delimited MCP stdio transport.
package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"sync"
	"time"

	"renderbus-mcp/internal/tools"
)

const Version = "0.1.1"
const MaxMessage = 1 << 20
const MaxConcurrent = 4

type obj = map[string]any
type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}
type session struct {
	mu          sync.Mutex
	pending     map[string]context.CancelFunc
	output      *json.Encoder
	stop        context.CancelFunc
	wg          sync.WaitGroup
	ready       bool
	initialized bool
	protocol    string
}

func idKey(id json.RawMessage) string {
	if len(id) == 0 {
		return ""
	}
	if id[0] == '"' {
		var value string
		if json.Unmarshal(id, &value) == nil {
			return "s:" + value
		}
	} else if _, err := strconv.ParseInt(string(id), 10, 64); err == nil {
		return "n:" + string(id)
	}
	return ""
}
func (s *session) sendLocked(id json.RawMessage, result any, code int, msg string) {
	response := obj{"jsonrpc": "2.0", "id": id}
	if code == 0 {
		response["result"] = result
	} else {
		response["error"] = obj{"code": code, "message": msg}
	}
	if err := s.output.Encode(response); err != nil {
		s.stop()
	}
}
func (s *session) dispatch(ctx context.Context, line []byte, svc tools.Service, timeout time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var req request
	if !json.Valid(line) {
		s.sendLocked(nil, nil, -32700, "Parse error")
		return
	}
	if json.Unmarshal(line, &req) != nil || req.JSONRPC != "2.0" || req.Method == "" {
		s.sendLocked(nil, nil, -32600, "Invalid request")
		return
	}
	key := idKey(req.ID)
	if req.ID == nil {
		switch req.Method {
		case "notifications/initialized":
			s.ready = s.initialized
		case "notifications/cancelled":
			var p struct {
				ID json.RawMessage `json:"requestId"`
			}
			if json.Unmarshal(req.Params, &p) == nil {
				if cancel := s.pending[idKey(p.ID)]; cancel != nil {
					cancel()
				}
			}
		}
		return
	}
	if key == "" || s.pending[key] != nil {
		s.sendLocked(nil, nil, -32600, "Invalid or duplicate id")
		return
	}
	send := func(result any) { s.sendLocked(req.ID, result, 0, "") }
	switch req.Method {
	case "ping":
		send(obj{})
		return
	case "initialize":
		var p struct {
			Protocol string `json:"protocolVersion"`
		}
		if s.initialized || json.Unmarshal(req.Params, &p) != nil || p.Protocol == "" {
			s.sendLocked(req.ID, nil, -32602, "Invalid initialization")
			return
		}
		s.protocol = "2025-06-18"
		if p.Protocol == "2024-11-05" || p.Protocol == "2025-03-26" {
			s.protocol = p.Protocol
		}
		s.initialized = true
		send(obj{"protocolVersion": s.protocol, "serverInfo": obj{"name": "renderbus-mcp", "version": Version}, "capabilities": obj{"tools": obj{"listChanged": false}}})
		return
	}
	if !s.ready {
		s.sendLocked(req.ID, nil, -32002, "Not initialized")
		return
	}
	switch req.Method {
	case "tools/list":
		send(obj{"tools": tools.Definitions()})
	case "tools/call":
		if len(s.pending) >= MaxConcurrent {
			s.sendLocked(req.ID, nil, -32000, "Too many concurrent calls")
			return
		}
		callCtx, cancel := context.WithTimeout(ctx, timeout)
		s.pending[key] = cancel
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer cancel()
			data, valid := svc.Call(callCtx, req.Params)
			s.mu.Lock()
			defer s.mu.Unlock()
			delete(s.pending, key)
			if errors.Is(callCtx.Err(), context.Canceled) {
				return
			}
			if !valid {
				s.sendLocked(req.ID, nil, -32602, "Unknown tool or invalid arguments")
				return
			}
			if callCtx.Err() != nil {
				data = obj{"error": "TIMEOUT"}
			}
			_, failed := data["error"]
			text, _ := json.Marshal(data)
			result := obj{"content": []obj{{"type": "text", "text": string(text)}}, "isError": failed}
			if s.protocol == "2025-06-18" {
				result["structuredContent"] = data
			}
			send(result)
		}()
	default:
		s.sendLocked(req.ID, nil, -32601, "Method not found")
	}
}

// Serve drains outstanding requests on EOF; parent cancellation stops in-flight children.
func Serve(parent context.Context, input io.Reader, output io.Writer, svc tools.Service, timeout time.Duration) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	s := session{pending: make(map[string]context.CancelFunc), output: json.NewEncoder(output), stop: cancel}
	lines := make(chan []byte)
	done := make(chan error, 1)
	go func() {
		reader := bufio.NewScanner(input)
		reader.Buffer(make([]byte, 4096), MaxMessage)
		for reader.Scan() {
			if len(reader.Bytes()) == 0 {
				continue
			}
			b := append([]byte(nil), reader.Bytes()...)
			select {
			case lines <- b:
			case <-ctx.Done():
				return
			}
		}
		done <- reader.Err()
	}()
	for {
		select {
		case <-ctx.Done():
			s.wg.Wait()
			return ctx.Err()
		case err := <-done:
			if err != nil {
				cancel()
			}
			s.wg.Wait()
			if err != nil {
				return err
			}
			return ctx.Err()
		case line := <-lines:
			s.dispatch(ctx, line, svc, timeout)
		}
	}
}
