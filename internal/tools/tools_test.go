package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

const job = "job_01ARZ3NDEKTSV4RRFFQ69G5FAV"

func TestReadOnlyMappings(t *testing.T) {
	cases := []struct{ name, in, argv, data, expected string }{
		{"rft_version", "{}", "version --json", `{"version":"26.1215.398-community.2","paths":"PRIVATE"}`, `"version":"26.1215.398-community.2"`},
		{"rft_task_list", `{"limit":1,"offset":3}`, "task list --limit 1 --offset 3 --json", `{"tasks":[{"id":9007199254740993,"status":"done","name":"PRIVATE"},{"id":20,"status":"failed"}]}`, `"task_id":"9007199254740993"`},
		{"rft_task_get", `{"task_id":"3"}`, "task get 3 --json", `{"id":3,"progress":35,"status":"rendering","frames_done":7,"alias":"PRIVATE"}`, `"frames_done":7`},
		{"rft_task_frames", `{"task_id":"3"}`, "task frames --task-id 3 --limit 20 --json", `{"columns":["STATUS","FRAME","OTHER"],"rows":[["completed","-3","PRIVATE"]]}`, `"frame":-3`},
		{"rft_job_list", `{"limit":2}`, "job list --limit 2 --json", `{"columns":["JOB_ID","STATUS","CURRENT","PERCENT"],"rows":[["` + job + `","done","PRIVATE","100%"]]}`, `"progress":100`},
		{"rft_job_get", `{"job_id":"` + job + `"}`, "job get " + job + " --json", `{"id":"` + job + `","status":"transferring","terminal":false,"progress":{"percent":1.5,"current_file":"PRIVATE"}}`, `"progress":1.5`},
	}
	if len(cases) != len(Definitions()) {
		t.Fatal("tool set drift")
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := Service{Run: func(_ context.Context, args []string) ([]byte, int) {
				if strings.Join(args, " ") != c.argv {
					t.Fatalf("unexpected argv: %q", args)
				}
				return []byte(`{"ok":true,"data":` + c.data + `,"message":"PRIVATE"}`), 0
			}}
			got, valid := svc.Call(context.Background(), json.RawMessage(`{"name":"`+c.name+`","arguments":`+c.in+`}`))
			b, _ := json.Marshal(got)
			if !valid || strings.Contains(string(b), "PRIVATE") || strings.Contains(string(b), `"task_id":"20"`) || !strings.Contains(string(b), c.expected) {
				t.Fatalf("%s", b)
			}
		})
	}
}
func TestDeniedBeforeLaunch(t *testing.T) {
	svc := Service{Run: func(context.Context, []string) ([]byte, int) { t.Fatal("backend invoked"); return nil, 0 }}
	for _, s := range []string{
		`{"name":"rft_task_delete"}`, `{"name":"rft_job_cancel"}`, `{"name":"rft_debug_api"}`,
		`{"name":"rft_task_get","arguments":{"task_id":"--help"}}`, `{"name":"rft_task_get","arguments":{"task_id":"1 & echo x"}}`,
		`{"name":"rft_task_get","arguments":{"task_id":"9999999999999999999"}}`, `{"name":"rft_task_get","arguments":{"task_id":42}}`,
		`{"name":"rft_job_get","arguments":{"job_id":"../job"}}`, `{"name":"rft_task_list","arguments":{"limit":101}}`,
		`{"name":"rft_task_list","arguments":{"offset":-1}}`, `{"name":"rft_version","arguments":{"path":"another"}}`,
		`{"name":"rft_task_frames","arguments":{"task_id":"1","flags":["--watch"]}}`, `{"name":"rft_job_list","arguments":null}`,
	} {
		if _, ok := svc.Call(context.Background(), []byte(s)); ok {
			t.Errorf("allowed %s", s)
		}
	}
}
func TestFailuresAreSanitized(t *testing.T) {
	for _, tc := range []struct {
		exit       int
		body, code string
	}{
		{3, "PRIVATE", "LOGIN_REQUIRED"}, {4, "PRIVATE", "PERMISSION_DENIED"},
		{8, `{"ok":false,"error":{"code":"E_DAEMON_UNREACHABLE","message":"PRIVATE"}}`, "E_DAEMON_UNREACHABLE"},
		{0, "broken: PRIVATE", "INCOMPATIBLE_RESPONSE"}, {0, `{"ok":true,"data":{"version":"PRIVATE"}}`, "INCOMPATIBLE_RESPONSE"},
		{0, `{"ok":false,"error":{"code":"PRIVATE"}}`, "CLI_FAILED"},
	} {
		svc := Service{Run: func(context.Context, []string) ([]byte, int) { return []byte(tc.body), tc.exit }}
		got, _ := svc.Call(context.Background(), []byte(`{"name":"rft_version"}`))
		b, _ := json.Marshal(got)
		if got["error"] != tc.code || strings.Contains(string(b), "PRIVATE") {
			t.Fatalf("%s", b)
		}
	}
}
