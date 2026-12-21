package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	const job = "job_01ARZ3NDEKTSV4RRFFQ69G5FAV"
	data := map[string]string{
		"version --json":                            `{"version":"1.2.3"}`,
		"task list --limit 20 --offset 0 --json":    `{"tasks":[{"id":3,"status":"done"}]}`,
		"task get 3 --json":                         `{"id":3,"status":"done","name":"PRIVATE"}`,
		"task frames --task-id 3 --limit 20 --json": `{"columns":["FRAME","STATUS"],"rows":[["1","done"]]}`,
		"job list --limit 20 --json":                `{"columns":["JOB_ID","STATUS"],"rows":[["` + job + `","running"]]}`,
		"job get " + job + " --json":                `{"id":"` + job + `","status":"running"}`,
	}[strings.Join(os.Args[1:], " ")]
	if data == "" {
		os.Exit(2)
	}
	fmt.Fprintln(os.Stderr, "PRIVATE")
	fmt.Printf(`{"ok":true,"data":%s,"log":"PRIVATE"}`, data)
}
