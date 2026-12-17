package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

// JSONSchema is the schema identifier emitted by every JSON command.
const JSONSchema = "tigo.cli/v1"

// jsonEnvelope wraps every JSON command payload with a stable schema marker
// and the command name.
type jsonEnvelope struct {
	Schema  string `json:"schema"`
	Command string `json:"command"`
	Data    any    `json:"data"`
}

// jsonTask is the machine-readable representation of a task.
type jsonTask struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Status      string   `json:"status"`
	Priority    int      `json:"priority"`
	Tags        []string `json:"tags"`
	Due         string   `json:"due,omitempty"`
	DueRFC3339  string   `json:"due_rfc3339,omitempty"`
	Description string   `json:"description,omitempty"`
}

// jsonTagCount is the machine-readable representation of one tag count.
type jsonTagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// jsonStats is the machine-readable representation of the stats command.
type jsonStats struct {
	Total   int `json:"total"`
	Open    int `json:"open"`
	Closed  int `json:"closed"`
	Other   int `json:"other"`
	Overdue int `json:"overdue"`
}

// jsonResult is returned by mutating commands in JSON mode.
type jsonResult struct {
	ID          string `json:"id"`
	Status      string `json:"status,omitempty"`
	Title       string `json:"title,omitempty"`
	OK          bool   `json:"ok"`
	Recoverable bool   `json:"recoverable,omitempty"`
	TrashEntry  string `json:"trash_entry,omitempty"`
}

// toJSONTask converts a task into its JSON representation.
func toJSONTask(t *task.Task, includeDescription bool) jsonTask {
	out := jsonTask{
		ID:       t.ID,
		Title:    t.Title,
		Status:   t.Status,
		Priority: t.Priority,
		Tags:     append([]string{}, t.Tags...),
		Due:      t.DueDate,
	}
	if t.DueDateTime != nil {
		out.DueRFC3339 = t.DueDateTime.Format("2006-01-02T15:04:05Z07:00")
	}
	if includeDescription {
		out.Description = t.Description
	}
	return out
}

// toJSONTasks converts a slice of tasks into its JSON representation.
func toJSONTasks(tasks []*task.Task) []jsonTask {
	out := make([]jsonTask, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, toJSONTask(t, false))
	}
	return out
}

// writeJSON writes v wrapped in the versioned tigo.cli/v1 envelope on stdout.
func writeJSON(command string, v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(jsonEnvelope{
		Schema:  JSONSchema,
		Command: command,
		Data:    v,
	})
}

// stripJSONFlags removes --json and --format json from args and reports
// whether JSON output was requested. Arguments after "--" are left untouched.
func stripJSONFlags(args []string) ([]string, bool, error) {
	out := make([]string, 0, len(args))
	jsonMode := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			out = append(out, args[i:]...)
			break
		}
		switch {
		case arg == "--json":
			jsonMode = true
		case arg == "--format":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--format requires a value")
			}
			if !strings.EqualFold(args[i+1], "json") {
				return nil, false, fmt.Errorf("unsupported format %q (only json is supported)", args[i+1])
			}
			jsonMode = true
			i++
		case strings.HasPrefix(arg, "--format="):
			value := strings.TrimPrefix(arg, "--format=")
			if !strings.EqualFold(value, "json") {
				return nil, false, fmt.Errorf("unsupported format %q (only json is supported)", value)
			}
			jsonMode = true
		default:
			out = append(out, arg)
		}
	}
	return out, jsonMode, nil
}
