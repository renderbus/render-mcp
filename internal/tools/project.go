package tools

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

var versionPattern = regexp.MustCompile(`^v?[0-9]+(\.[0-9]+){1,3}([-+][A-Za-z0-9.-]{1,40})?$`)

func status(s string) string {
	switch s {
	case "waiting", "rendering", "preparing", "stopped", "stopped_timeout", "done", "done_with_failed", "abandoned", "awaiting_fullspeed", "failed", "analysing", "submitting", "submit_failed", "done_with_stopped", "updating", "completed", "waiting_deps", "vice_waiting", "queued", "transferring", "paused", "canceling", "canceled", "orphaned", "running":
		return s
	}
	return "unknown"
}

type task struct {
	ID       json.Number `json:"id"`
	Status   string      `json:"status"`
	Progress *int        `json:"progress"`
	Frames   *int        `json:"frames"`
	Done     *int        `json:"frames_done"`
	Failed   *int        `json:"frames_failed"`
}

func (t task) view() (Object, bool) {
	if !validTask(t.ID.String()) || t.Status == "" {
		return nil, false
	}
	out := Object{"task_id": t.ID.String(), "status": status(t.Status)}
	for k, v := range map[string]*int{"progress": t.Progress, "frames": t.Frames, "frames_done": t.Done, "frames_failed": t.Failed} {
		if v != nil && *v >= 0 && (k != "progress" || *v <= 100) {
			out[k] = *v
		}
	}
	return out, true
}

type table struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
}

func (t table) view(name string, limit int) (Object, bool) {
	idKey := map[string]string{"rft_task_frames": "FRAME", "rft_job_list": "JOB_ID", "rft_task_list": "TASK_ID"}[name]
	index := map[string]int{}
	for i, k := range t.Columns {
		index[k] = i
	}
	if _, ok := index[idKey]; !ok {
		return nil, false
	}
	if _, ok := index["STATUS"]; !ok {
		return nil, false
	}
	items := []Object{}
	for _, row := range t.Rows {
		if len(items) >= limit {
			break
		}
		if len(row) != len(t.Columns) {
			return nil, false
		}
		id := row[index[idKey]]
		item := Object{"status": status(row[index["STATUS"]])}
		switch idKey {
		case "FRAME":
			frame, err := strconv.ParseInt(id, 10, 32)
			if err != nil {
				return nil, false
			}
			item["frame"] = frame
		case "JOB_ID":
			if !jobID.MatchString(id) {
				return nil, false
			}
			item["job_id"] = id
		case "TASK_ID":
			if !validTask(id) {
				return nil, false
			}
			item["task_id"] = id
		}
		for _, key := range []string{"PERCENT", "PROGRESS"} {
			if i, ok := index[key]; ok {
				if val, err := strconv.ParseFloat(strings.TrimSuffix(row[i], "%"), 64); err == nil && val >= 0 && val <= 100 {
					item["progress"] = val
				}
			}
		}
		items = append(items, item)
	}
	return Object{"items": items, "count": len(items)}, true
}

// Decode only fields the bridge can disclose. Never forward free text or nested raw objects.
func project(name string, data json.RawMessage, limit int) (Object, bool) {
	switch name {
	case "rft_version":
		var v struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(data, &v) != nil || !versionPattern.MatchString(v.Version) {
			return nil, false
		}
		return Object{"version": v.Version}, true
	case "rft_task_get":
		var v task
		if json.Unmarshal(data, &v) != nil {
			return nil, false
		}
		return v.view()
	case "rft_job_get":
		var j struct {
			ID       string `json:"id"`
			Status   string `json:"status"`
			Terminal *bool  `json:"terminal"`
			Progress struct {
				Percent *float64 `json:"percent"`
			} `json:"progress"`
		}
		if json.Unmarshal(data, &j) != nil || !jobID.MatchString(j.ID) || j.Status == "" {
			return nil, false
		}
		out := Object{"job_id": j.ID, "status": status(j.Status)}
		if j.Terminal != nil {
			out["terminal"] = *j.Terminal
		}
		if p := j.Progress.Percent; p != nil && *p >= 0 && *p <= 100 {
			out["progress"] = *p
		}
		return out, true
	case "rft_task_list":
		var v struct {
			Tasks []task `json:"tasks"`
		}
		if json.Unmarshal(data, &v) != nil {
			return nil, false
		}
		if v.Tasks != nil {
			items := []Object{}
			for _, t := range v.Tasks {
				if len(items) >= limit {
					break
				}
				item, ok := t.view()
				if !ok {
					return nil, false
				}
				items = append(items, item)
			}
			return Object{"items": items, "count": len(items)}, true
		}
	}
	var t table
	if json.Unmarshal(data, &t) != nil {
		return nil, false
	}
	return t.view(name, limit)
}
