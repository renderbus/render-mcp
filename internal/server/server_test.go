package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"renderbus-mcp/internal/cliadapter"
	"renderbus-mcp/internal/tools"
	"strings"
	"testing"
	"time"
)

const initLines = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
`
const call = `{"jsonrpc":"2.0","id":"a","method":"tools/call","params":{"name":"rft_version"}}`

func exchange(t *testing.T, s string, svc tools.Service) []obj {
	t.Helper()
	var out bytes.Buffer
	if err := Serve(context.Background(), strings.NewReader(s), &out, svc, 50*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	var result []obj
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var v obj
		if json.Unmarshal([]byte(line), &v) != nil || v["jsonrpc"] != "2.0" {
			t.Fatalf("not a protocol message: %s", line)
		}
		result = append(result, v)
	}
	return result
}
func TestDiscoveryDoesNotNeedCLI(t *testing.T) {
	got := exchange(t, initLines+`{"jsonrpc":"2.0","id":2,"method":"tools/list"}
`+call, tools.Service{Run: cliadapter.New("")})
	if len(got) != 3 {
		t.Fatal(got)
	}
	list := got[1]["result"].(obj)["tools"].([]any)
	if len(list) != 6 {
		t.Fatal(list)
	}
	for _, v := range list {
		if v.(obj)["annotations"].(obj)["readOnlyHint"] != true {
			t.Fatal(v)
		}
	}
	if got[2]["result"].(obj)["isError"] != true || !strings.Contains(fmt.Sprint(got[2]), "CLI_NOT_CONFIGURED") {
		t.Fatal(got)
	}
}
func TestProtocolErrors(t *testing.T) {
	got := exchange(t, "bad\n"+call+"\n"+initLines+`{"jsonrpc":"2.0","id":"p","method":"ping"}
{"jsonrpc":"2.0","id":4,"method":"resources/list"}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"rft_task_submit"}}`, tools.Service{})
	for n, code := range map[int]float64{0: -32700, 1: -32002, 4: -32601, 5: -32602} {
		if got[n]["error"].(obj)["code"] != code {
			t.Fatal(got)
		}
	}
}
func TestDeadlineAndCancellation(t *testing.T) {
	svc := tools.Service{Run: func(ctx context.Context, args []string) ([]byte, int) { <-ctx.Done(); return nil, -1 }}
	got := exchange(t, initLines+call, svc)
	if !strings.Contains(fmt.Sprint(got), "TIMEOUT") {
		t.Fatal(got)
	}
	got = exchange(t, initLines+call+"\n"+`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"a"}}`, svc)
	if len(got) != 1 {
		t.Fatal(got)
	}
}
func TestNegotiationAndSize(t *testing.T) {
	for _, protocol := range []string{"2024-11-05", "2025-03-26", "2025-06-18"} {
		got := exchange(t, strings.Replace(initLines, "2025-06-18", protocol, 1), tools.Service{})
		if got[0]["result"].(obj)["protocolVersion"] != protocol {
			t.Fatal(got)
		}
	}
	if Serve(context.Background(), strings.NewReader(strings.Repeat("x", MaxMessage+8)), &bytes.Buffer{}, tools.Service{}, time.Second) == nil {
		t.Fatal("oversize accepted")
	}
}
