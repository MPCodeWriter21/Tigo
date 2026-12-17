// Package cli implements the command-line interface for Tigo.
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/db"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

// Run executes a CLI command against the given tigo root and config.
func Run(root string, cfg *config.TigoConfig, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("no command specified; use 'help' for available commands")
	}

	cmd := args[0]
	cmdArgs, jsonOutput, err := stripJSONFlags(args[1:])
	if err != nil {
		return err
	}

	switch cmd {
	case "help":
		return cmdHelp(cmdArgs)
	case "create":
		return cmdCreate(root, cfg, cmdArgs, jsonOutput)
	case "list":
		return cmdList(root, cfg, cmdArgs, jsonOutput)
	case "show":
		return cmdShow(root, cmdArgs, jsonOutput)
	case "edit":
		return cmdEdit(root, cmdArgs, jsonOutput)
	case "delete":
		return cmdDelete(root, cmdArgs, jsonOutput)
	case "undo":
		return cmdUndo(root, cmdArgs, jsonOutput)
	case "close":
		return cmdClose(root, cmdArgs, jsonOutput)
	case "open":
		return cmdOpen(root, cmdArgs, jsonOutput)
	case "tags":
		return cmdTags(root, cmdArgs, jsonOutput)
	case "top":
		return cmdTop(root, cmdArgs, jsonOutput)
	case "next":
		return cmdNext(root, cmdArgs, jsonOutput)
	case "overdue":
		return cmdOverdue(root, cfg, cmdArgs, jsonOutput)
	case "search":
		return cmdSearch(root, cfg, cmdArgs, jsonOutput)
	case "stats":
		return cmdStats(root, cmdArgs, jsonOutput)
	default:
		return fmt.Errorf("unknown command: %q; use 'help' for available commands", cmd)
	}
}

// PrintHelp prints the help text for all CLI commands.
func PrintHelp() {
	fmt.Println("  help [cmd]              Show help for a command")
	fmt.Println("  create <title>          Create a new task")
	fmt.Println("  list                    List tasks")
	fmt.Println("  show <id>               Show task details")
	fmt.Println("  edit <id>               Edit a task")
	fmt.Println("  delete <id>             Move a task to trash (use --permanent --yes to erase)")
	fmt.Println("  undo [id]               Restore the latest or matching trashed task")
	fmt.Println("  open <id>               Set a task's status to OPEN")
	fmt.Println("  close <id>              Set a task's status to CLOSED")
	fmt.Println("  tags                    Show task counts per tag")
	fmt.Println("  top <n>                 Show top n tasks by priority")
	fmt.Println("  next                    Show the next task due")
	fmt.Println("  overdue                 Show overdue tasks")
	fmt.Println("  search <query>          Search tasks by title/description/tags/ID")
	fmt.Println("  stats                   Show task statistics")
	fmt.Println()
	fmt.Println("Global output flags (accepted by every command):")
	fmt.Println("  --json, --format json   Emit machine-readable JSON on stdout")
	fmt.Println("  --print-id              (create only) Print only the new task ID")
	fmt.Println()
	fmt.Println("Use 'help <cmd>' for detailed usage of a specific command.")
}

// loadAllTasks loads and parses all tasks from the root directory.
func loadAllTasks(root string) ([]*task.Task, error) {
	ids, err := db.DiscoverTasks(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var tasks []*task.Task
	for _, id := range ids {
		t, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
		if err != nil {
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// resolveTaskID returns id when it is a full valid task ID. Otherwise it
// matches id against discovered task IDs by unique prefix or suffix.
func resolveTaskID(root, id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("invalid task ID %q", id)
	}
	if db.IsValidTaskID(id) {
		return id, nil
	}
	ids, err := db.DiscoverTasks(root)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("task %q not found", id)
		}
		return "", err
	}
	var matches []string
	for _, candidate := range ids {
		if !db.IsValidTaskID(candidate) {
			continue
		}
		if strings.HasPrefix(candidate, id) || strings.HasSuffix(candidate, id) {
			matches = append(matches, candidate)
		}
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("task %q not found", id)
	case 1:
		return matches[0], nil
	default:
		sort.Strings(matches)
		return "", fmt.Errorf("ambiguous task ID %q: matches %s", id, strings.Join(matches, ", "))
	}
}

// findTaskByIDLocked acquires the task lock and parses the task.
// The caller must call the returned unlock function.
func findTaskByIDLocked(root, id string) (*task.Task, func(), error) {
	resolved, err := resolveTaskID(root, id)
	if err != nil {
		return nil, nil, err
	}
	id = resolved
	unlock, err := db.LockTask(root, id)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("task %q not found", id)
		}
		return nil, nil, err
	}
	t, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		unlock()
		if os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("task %q not found", id)
		}
		return nil, nil, err
	}
	return t, unlock, nil
}

// findTaskByID finds a single task by its ID.
func findTaskByID(root, id string) (*task.Task, error) {
	resolved, err := resolveTaskID(root, id)
	if err != nil {
		return nil, err
	}
	id = resolved
	taskPath := filepath.Join(root, id, "TASK.md")
	if _, err := os.Stat(taskPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("task %q not found", id)
	}
	return task.Parse(id, taskPath)
}

// matchesStatusFilter applies a raw --status value.
// The default (empty) matches every status except CLOSED, matching the TUI.
func matchesStatusFilter(t *task.Task, raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return !strings.EqualFold(t.Status, "CLOSED")
	}
	if raw == "*" {
		return true
	}
	for part := range strings.SplitSeq(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" && strings.EqualFold(part, t.Status) {
			return true
		}
	}
	return false
}

// isTaskOverdue reports whether the task has a due date before now.
func isTaskOverdue(t *task.Task, now time.Time) bool {
	return t.DueDateTime != nil && t.DueDateTime.Before(now)
}

// splitTags splits a comma-separated tag list, trimming and dropping empties.
func splitTags(raw string) []string {
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		tag := strings.TrimSpace(part)
		if tag != "" {
			out = append(out, tag)
		}
	}
	return out
}

// normalizeTags trims, drops empties, and deduplicates tags
// case-insensitively while preserving first-seen spelling and order.
func normalizeTags(raw string) []string {
	return addTagUnique(nil, raw)
}

// addTagUnique appends tags not already present (case-insensitively).
func addTagUnique(existing []string, raw string) []string {
	for _, tag := range splitTags(raw) {
		found := false
		for _, cur := range existing {
			if strings.EqualFold(cur, tag) {
				found = true
				break
			}
		}
		if !found {
			existing = append(existing, tag)
		}
	}
	return existing
}

// removeTagsFold removes tags case-insensitively.
func removeTagsFold(existing []string, raw string) []string {
	remove := make(map[string]struct{})
	for _, tag := range splitTags(raw) {
		remove[strings.ToLower(tag)] = struct{}{}
	}
	out := make([]string, 0, len(existing))
	for _, tag := range existing {
		if _, drop := remove[strings.ToLower(tag)]; !drop {
			out = append(out, tag)
		}
	}
	return out
}

// appendDescriptionParagraph appends text as a new paragraph to description.
func appendDescriptionParagraph(description, text string) string {
	if description == "" {
		return text
	}
	if text == "" {
		return description
	}
	return strings.TrimRight(description, "\n") + "\n\n" + text
}

// formatTaskShort formats a task as a compact one-liner.
func formatTaskShort(t *task.Task) string {
	due := ""
	if t.DueDate != "" {
		due = " DUE:" + t.DueDate
	}
	tags := ""
	if len(t.Tags) > 0 {
		tags = " [" + strings.Join(t.Tags, ", ") + "]"
	}
	return fmt.Sprintf("%s %s P:%d %s%s%s", t.ID, t.Status, t.Priority, t.Title, tags, due)
}

// cmdHelp prints help for a specific command or lists all commands.
func cmdHelp(args []string) error {
	if len(args) == 0 {
		PrintHelp()
		return nil
	}

	cmd := args[0]
	switch cmd {
	case "create":
		fmt.Println("Usage: create <title> [--priority <n>] [--tags <t1,t2>] [--due <date>] [--description <text>] [--print-id]")
		fmt.Println("  Create a new task with the given title and optional attributes.")
		fmt.Println("  --print-id prints only the new task ID.")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c create \"Fix login bug\"")
		fmt.Println("  tigo -c create \"Write docs\" --priority 80 --tags documentation,urgent")
		fmt.Println("  tigo -c create \"Buy groceries\" --due tomorrow --priority 30")
		fmt.Println("  tigo -c create \"Release v2.0\" --priority 100 --due 2026-12-31 --tags release")
	case "list":
		fmt.Println("Usage: list [--status <status>] [--tag <tag>] [--priority-min <n>] [--priority-max <n>] [--sort <field>] [--limit <n>]")
		fmt.Println("  List tasks, optionally filtered and sorted.")
		fmt.Println("  --status: open, closed, *, or comma-separated (default: all except closed)")
		fmt.Println("  --sort: id, priority, due-date, title (default: from config)")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c list")
		fmt.Println("  tigo -c list --status open")
		fmt.Println("  tigo -c list --status *")
		fmt.Println("  tigo -c list --status open,closed")
		fmt.Println("  tigo -c list --tag urgent --priority-min 50")
		fmt.Println("  tigo -c list --sort priority --limit 5")
	case "show":
		fmt.Println("Usage: show <id>")
		fmt.Println("  Show the full details of a task.")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c show 20260630-123456")
	case "edit":
		fmt.Println("Usage: edit <id> [--title <t>] [--priority <n>] [--tags <t1,t2>] [--add-tag <tag>] [--remove-tag <tag>] [--due <date>] [--description <text>] [--description-file <path>] [--append-description <text>] [--status <status>]")
		fmt.Println("  Edit an existing task. Only provided fields are changed.")
		fmt.Println("  --tags and --description replace the whole field.")
		fmt.Println("  --add-tag and --remove-tag change individual tags (comma-separated, repeatable).")
		fmt.Println("  --append-description adds a paragraph; --description-file reads text from a file.")
		fmt.Println("  Use --due \"\" to clear the due date.")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c edit 20260630-123456 --priority 90 --status closed")
		fmt.Println("  tigo -c edit 20260630-123456 --title \"New title\" --tags bug,frontend")
		fmt.Println("  tigo -c edit 20260630-123456 --due \"next week\" --description \"Updated description\"")
	case "delete":
		fmt.Println("Usage: delete <id> [--permanent --yes]")
		fmt.Println("  Move a task to the project-local trash so it can be undone.")
		fmt.Println("  --permanent --yes permanently removes the task directory.")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c delete 20260630-123456")
		fmt.Println("  tigo -c delete 20260630-123456 --permanent --yes")
	case "undo":
		fmt.Println("Usage: undo [id]")
		fmt.Println("  Restore the most recently deleted task, or the matching trashed task.")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c undo")
		fmt.Println("  tigo -c undo 20260630-123456")
	case "open":
		fmt.Println("Usage: open <id>")
		fmt.Println("  Set the task's status to OPEN.")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c open 20260630-123456")
	case "close":
		fmt.Println("Usage: close <id>")
		fmt.Println("  Set the task's status to CLOSED.")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c close 20260630-123456")
	case "tags":
		fmt.Println("Usage: tags [--status <status>] [--sort <name|count>]")
		fmt.Println("  Show the number of tasks per tag.")
		fmt.Println("  --status: open, closed, *, or comma-separated (default: all except closed)")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c tags")
		fmt.Println("  tigo -c tags --status open")
		fmt.Println("  tigo -c tags --status *")
		fmt.Println("  tigo -c tags --sort count")
	case "top":
		fmt.Println("Usage: top <n> [--status <status>]")
		fmt.Println("  Show the top n tasks by priority (highest first).")
		fmt.Println("  --status: open, closed, *, or comma-separated (default: all except closed)")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c top 5")
		fmt.Println("  tigo -c top 10 --status open")
		fmt.Println("  tigo -c top 5 --status *")
	case "next":
		fmt.Println("Usage: next [--status <status>]")
		fmt.Println("  Show the next task due.")
		fmt.Println("  --status: open, closed, *, or comma-separated (default: all except closed)")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c next")
		fmt.Println("  tigo -c next --status open")
		fmt.Println("  tigo -c next --status *")
	case "overdue":
		fmt.Println("Usage: overdue [--status <status>]")
		fmt.Println("  Show all overdue tasks.")
		fmt.Println("  --status: open, closed, *, or comma-separated (default: all except closed)")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c overdue")
		fmt.Println("  tigo -c overdue --status open")
		fmt.Println("  tigo -c overdue --status *")
	case "search":
		fmt.Println("Usage: search <query> [--status <status>] [--limit <n>]")
		fmt.Println("  Search tasks by title, description, tags, or task ID.")
		fmt.Println("  --status: open, closed, *, or comma-separated (default: all except closed)")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c search database")
		fmt.Println("  tigo -c search urgent --status open --limit 5")
		fmt.Println("  tigo -c search bug --status open,closed")
	case "stats":
		fmt.Println("Usage: stats")
		fmt.Println("  Show task statistics (total, open, closed, overdue).")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  tigo -c stats")
	default:
		return fmt.Errorf("unknown command: %q", cmd)
	}
	return nil
}

// cmdCreate handles the 'create' command.
func cmdCreate(root string, cfg *config.TigoConfig, args []string, jsonOutput bool) error {
	title := ""
	hasTitle := false
	priority := cfg.DefaultPriority
	var tags []string
	var dueDate, description string
	printID := false
	positionalOnly := false

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if !positionalOnly && (arg == "-h" || arg == "--help") {
			return cmdHelp([]string{"create"})
		}
		if !positionalOnly && arg == "--" {
			positionalOnly = true
			continue
		}

		if !positionalOnly && strings.HasPrefix(arg, "-") {
			switch arg {
			case "--priority":
				if i+1 >= len(args) {
					return fmt.Errorf("--priority requires a value")
				}
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("invalid priority: %q", args[i+1])
				}
				if p < 0 {
					return fmt.Errorf("priority must be non-negative")
				}
				priority = p
				i++
			case "--tags":
				if i+1 >= len(args) {
					return fmt.Errorf("--tags requires a value")
				}
				tags = addTagUnique(tags, args[i+1])
				i++
			case "--due":
				if i+1 >= len(args) {
					return fmt.Errorf("--due requires a value")
				}
				dueDate = args[i+1]
				// Validate the due date is parseable
				if utils.ParseDueDateTime(dueDate) == nil {
					// Try relative date parsing
					parsed, _, err := utils.ParseRelativeDateTime(dueDate)
					if err != nil {
						return fmt.Errorf("invalid due date: %q (use YYYY-MM-DD or relative like 'tomorrow', '3 days')", dueDate)
					}
					dueDate = parsed
				}
				i++
			case "--description":
				if i+1 >= len(args) {
					return fmt.Errorf("--description requires a value")
				}
				description = args[i+1]
				i++
			case "--print-id":
				printID = true
			default:
				return fmt.Errorf("unknown flag: %q", arg)
			}
			continue
		}

		if hasTitle {
			return fmt.Errorf("unexpected argument %q: create accepts a single title", arg)
		}
		title = arg
		hasTitle = true
	}

	if !hasTitle {
		return fmt.Errorf("usage: create <title> [--priority <n>] [--tags <t1,t2>] [--due <date>] [--description <text>]")
	}

	if err := db.Init(root); err != nil {
		return err
	}
	id, err := db.CreateNewTask(root, title, priority, tags, dueDate, description)
	if err != nil {
		return err
	}
	if jsonOutput {
		t, err := findTaskByID(root, id)
		if err != nil {
			return err
		}
		return writeJSON("create", toJSONTask(t, true))
	}
	if printID {
		fmt.Println(id)
		return nil
	}
	fmt.Printf("Created task %s: %s\n", id, title)
	return nil
}

// cmdList handles the 'list' command.
func cmdList(root string, cfg *config.TigoConfig, args []string, jsonOutput bool) error {
	statusFilter := ""
	tagFilter := ""
	priorityMin := -1
	priorityMax := -1
	sortBy := cfg.SortBy
	limit := -1

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--status":
			if i+1 >= len(args) {
				return fmt.Errorf("--status requires a value")
			}
			statusFilter = args[i+1]
			i++
		case "--tag":
			if i+1 >= len(args) {
				return fmt.Errorf("--tag requires a value")
			}
			tagFilter = args[i+1]
			i++
		case "--priority-min":
			if i+1 >= len(args) {
				return fmt.Errorf("--priority-min requires a value")
			}
			p, err := strconv.Atoi(args[i+1])
			if err != nil {
				return fmt.Errorf("invalid priority: %q", args[i+1])
			}
			priorityMin = p
			i++
		case "--priority-max":
			if i+1 >= len(args) {
				return fmt.Errorf("--priority-max requires a value")
			}
			p, err := strconv.Atoi(args[i+1])
			if err != nil {
				return fmt.Errorf("invalid priority: %q", args[i+1])
			}
			priorityMax = p
			i++
		case "--sort":
			if i+1 >= len(args) {
				return fmt.Errorf("--sort requires a value")
			}
			sortBy = args[i+1]
			if sortBy != "id" && sortBy != "priority" && sortBy != "due-date" && sortBy != "title" {
				return fmt.Errorf("sort must be one of: id, priority, due-date, title")
			}
			i++
		case "--limit":
			if i+1 >= len(args) {
				return fmt.Errorf("--limit requires a value")
			}
			l, err := strconv.Atoi(args[i+1])
			if err != nil || l <= 0 {
				return fmt.Errorf("invalid limit: %q", args[i+1])
			}
			limit = l
			i++
		default:
			return fmt.Errorf("unknown flag: %q", args[i])
		}
	}

	tasks, err := loadAllTasks(root)
	if err != nil {
		return err
	}

	// Apply filters
	var filtered []*task.Task
	for _, t := range tasks {
		if !matchesStatusFilter(t, statusFilter) {
			continue
		}
		if tagFilter != "" {
			match := false
			for _, tag := range t.Tags {
				if strings.EqualFold(tag, tagFilter) {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}
		if priorityMin >= 0 && t.Priority < priorityMin {
			continue
		}
		if priorityMax >= 0 && t.Priority > priorityMax {
			continue
		}
		filtered = append(filtered, t)
	}

	// Sort
	switch sortBy {
	case "id":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].ID < filtered[j].ID
		})
	case "priority":
		sort.Slice(filtered, func(i, j int) bool {
			if filtered[i].Priority != filtered[j].Priority {
				return filtered[i].Priority > filtered[j].Priority
			}
			return filtered[i].ID < filtered[j].ID
		})
	case "due-date":
		sort.Slice(filtered, func(i, j int) bool {
			ai, aj := filtered[i], filtered[j]
			if ai.DueDateTime == nil && aj.DueDateTime == nil {
				return ai.ID < aj.ID
			}
			if ai.DueDateTime == nil {
				return false
			}
			if aj.DueDateTime == nil {
				return true
			}
			return ai.DueDateTime.Before(*aj.DueDateTime)
		})
	case "title":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].Title < filtered[j].Title
		})
	}

	if limit > 0 && len(filtered) > limit {
		filtered = filtered[:limit]
	}

	if jsonOutput {
		return writeJSON("list", toJSONTasks(filtered))
	}
	if len(filtered) == 0 {
		fmt.Println("No tasks found.")
		return nil
	}
	for _, t := range filtered {
		fmt.Println(formatTaskShort(t))
	}
	return nil
}

// cmdShow handles the 'show' command.
func cmdShow(root string, args []string, jsonOutput bool) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: show <id>")
	}

	t, err := findTaskByID(root, args[0])
	if err != nil {
		return err
	}

	if jsonOutput {
		return writeJSON("show", toJSONTask(t, true))
	}

	fmt.Printf("ID:          %s\n", t.ID)
	fmt.Printf("Title:       %s\n", t.Title)
	fmt.Printf("Status:      %s\n", t.Status)
	fmt.Printf("Priority:    %d\n", t.Priority)
	if len(t.Tags) > 0 {
		fmt.Printf("Tags:        %s\n", strings.Join(t.Tags, ", "))
	}
	if t.DueDate != "" {
		fmt.Printf("Due:         %s\n", t.DueDate)
	}
	if t.Description != "" {
		fmt.Println("Description:")
		for _, line := range strings.Split(t.Description, "\n") {
			fmt.Printf("  %s\n", line)
		}
	}
	return nil
}

// cmdEdit handles the 'edit' command.
func cmdEdit(root string, args []string, jsonOutput bool) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: edit <id> [--title <t>] [--priority <n>] [--tags <t1,t2>] [--add-tag <tag>] [--remove-tag <tag>] [--due <date>] [--description <text>] [--description-file <path>] [--append-description <text>] [--status <status>]")
	}

	t, unlock, err := findTaskByIDLocked(root, args[0])
	if err != nil {
		return err
	}
	defer unlock()

	hasChanges := false
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--title":
			if i+1 >= len(args) {
				return fmt.Errorf("--title requires a value")
			}
			t.Title = args[i+1]
			hasChanges = true
			i++
		case "--priority":
			if i+1 >= len(args) {
				return fmt.Errorf("--priority requires a value")
			}
			p, err := strconv.Atoi(args[i+1])
			if err != nil {
				return fmt.Errorf("invalid priority: %q", args[i+1])
			}
			if p < 0 {
				return fmt.Errorf("priority must be non-negative")
			}
			t.Priority = p
			hasChanges = true
			i++
		case "--tags":
			if i+1 >= len(args) {
				return fmt.Errorf("--tags requires a value")
			}
			t.Tags = normalizeTags(args[i+1])
			hasChanges = true
			i++
		case "--add-tag":
			if i+1 >= len(args) {
				return fmt.Errorf("--add-tag requires a value")
			}
			t.Tags = addTagUnique(t.Tags, args[i+1])
			hasChanges = true
			i++
		case "--remove-tag":
			if i+1 >= len(args) {
				return fmt.Errorf("--remove-tag requires a value")
			}
			t.Tags = removeTagsFold(t.Tags, args[i+1])
			hasChanges = true
			i++
		case "--due":
			if i+1 >= len(args) {
				return fmt.Errorf("--due requires a value")
			}
			dueDate := args[i+1]
			if dueDate == "" {
				t.DueDate = ""
				t.DueDateTime = nil
				hasChanges = true
				i++
				continue
			}
			if utils.ParseDueDateTime(dueDate) == nil {
				parsed, _, err := utils.ParseRelativeDateTime(dueDate)
				if err != nil {
					return fmt.Errorf("invalid due date: %q", dueDate)
				}
				dueDate = parsed
			}
			t.DueDate = dueDate
			t.DueDateTime = utils.ParseDueDateTime(dueDate)
			hasChanges = true
			i++
		case "--description":
			if i+1 >= len(args) {
				return fmt.Errorf("--description requires a value")
			}
			t.Description = args[i+1]
			hasChanges = true
			i++
		case "--description-file":
			if i+1 >= len(args) {
				return fmt.Errorf("--description-file requires a value")
			}
			data, err := os.ReadFile(args[i+1])
			if err != nil {
				return fmt.Errorf("read description file: %w", err)
			}
			t.Description = strings.TrimRight(string(data), "\r\n")
			hasChanges = true
			i++
		case "--append-description":
			if i+1 >= len(args) {
				return fmt.Errorf("--append-description requires a value")
			}
			t.Description = appendDescriptionParagraph(t.Description, args[i+1])
			hasChanges = true
			i++
		case "--status":
			if i+1 >= len(args) {
				return fmt.Errorf("--status requires a value")
			}
			t.Status = strings.ToUpper(args[i+1])
			hasChanges = true
			i++
		default:
			return fmt.Errorf("unknown flag: %q", args[i])
		}
	}

	if !hasChanges {
		return fmt.Errorf("no changes provided; use --title, --priority, --tags, --due, --description, or --status")
	}

	if err := task.Serialize(t, filepath.Join(root, t.ID, "TASK.md")); err != nil {
		return fmt.Errorf("save task: %w", err)
	}
	if jsonOutput {
		return writeJSON("edit", toJSONTask(t, true))
	}
	fmt.Printf("Updated task %s\n", t.ID)
	return nil
}

// cmdDelete handles the 'delete' command. Deletion moves the task to trash
// unless --permanent --yes is supplied.
func cmdDelete(root string, args []string, jsonOutput bool) error {
	permanent := false
	confirmed := false
	var idArg string
	for _, arg := range args {
		switch arg {
		case "--permanent":
			permanent = true
		case "--yes":
			confirmed = true
		default:
			if strings.HasPrefix(arg, "-") {
				return fmt.Errorf("unknown flag: %q", arg)
			}
			if idArg != "" {
				return fmt.Errorf("unexpected argument %q", arg)
			}
			idArg = arg
		}
	}
	if idArg == "" {
		return fmt.Errorf("usage: delete <id> [--permanent --yes]")
	}
	if permanent && !confirmed {
		return fmt.Errorf("permanent delete requires --yes")
	}

	id, err := resolveTaskID(root, idArg)
	if err != nil {
		return err
	}
	if permanent {
		if err := db.DeleteTask(root, id); err != nil {
			return err
		}
		if jsonOutput {
			return writeJSON("delete", jsonResult{ID: id, OK: true})
		}
		fmt.Printf("Permanently deleted task %s\n", id)
		return nil
	}

	entry, err := db.TrashTask(root, id)
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSON("delete", jsonResult{
			ID:          id,
			OK:          true,
			Recoverable: true,
			TrashEntry:  entry.Entry,
		})
	}
	fmt.Printf("Deleted task %s (moved to trash %s; run 'undo' to restore)\n", id, entry.Entry)
	return nil
}

// cmdUndo handles the 'undo' command, restoring a task from trash.
func cmdUndo(root string, args []string, jsonOutput bool) error {
	target := ""
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			return fmt.Errorf("unknown flag: %q", arg)
		}
		if target != "" {
			return fmt.Errorf("unexpected argument %q", arg)
		}
		target = arg
	}
	if target != "" {
		// Accept full IDs, prefix/suffix resolution only for IDs; entry names
		// are handled directly by RestoreTask.
		if resolved, err := resolveTaskID(root, target); err == nil {
			target = resolved
		}
	}
	entry, err := db.RestoreTask(root, target)
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSON("undo", jsonResult{
			ID:          entry.ID,
			Title:       entry.Title,
			OK:          true,
			Recoverable: true,
			TrashEntry:  entry.Entry,
		})
	}
	fmt.Printf("Restored task %s\n", entry.ID)
	return nil
}

// cmdClose handles the 'close' command.
func cmdClose(root string, args []string, jsonOutput bool) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: close <id>")
	}

	t, unlock, err := findTaskByIDLocked(root, args[0])
	if err != nil {
		return err
	}
	defer unlock()
	if t.Status == "CLOSED" {
		if jsonOutput {
			return writeJSON("close", jsonResult{ID: t.ID, Status: t.Status, OK: true})
		}
		fmt.Printf("Task %s is already closed.\n", t.ID)
		return nil
	}

	_, err = db.SetStatus(root, t, "CLOSED")
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSON("close", jsonResult{ID: t.ID, Status: t.Status, OK: true})
	}
	fmt.Printf("Closed task %s\n", t.ID)
	return nil
}

// cmdOpen handles the 'open' command.
func cmdOpen(root string, args []string, jsonOutput bool) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: open <id>")
	}

	t, unlock, err := findTaskByIDLocked(root, args[0])
	if err != nil {
		return err
	}
	defer unlock()
	if t.Status == "OPEN" {
		if jsonOutput {
			return writeJSON("open", jsonResult{ID: t.ID, Status: t.Status, OK: true})
		}
		fmt.Printf("Task %s is already open.\n", t.ID)
		return nil
	}

	_, err = db.SetStatus(root, t, "OPEN")
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSON("open", jsonResult{ID: t.ID, Status: t.Status, OK: true})
	}
	fmt.Printf("Opened task %s\n", t.ID)
	return nil
}

// cmdTags handles the 'tags' command.
func cmdTags(root string, args []string, jsonOutput bool) error {
	statusFilter := ""
	sortBy := "count"

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--status":
			if i+1 >= len(args) {
				return fmt.Errorf("--status requires a value")
			}
			statusFilter = args[i+1]
			i++
		case "--sort":
			if i+1 >= len(args) {
				return fmt.Errorf("--sort requires a value")
			}
			sortBy = args[i+1]
			if sortBy != "name" && sortBy != "count" {
				return fmt.Errorf("sort must be 'name' or 'count', got %q", args[i+1])
			}
			i++
		default:
			return fmt.Errorf("unknown flag: %q", args[i])
		}
	}

	tasks, err := loadAllTasks(root)
	if err != nil {
		return err
	}

	type tagAggregate struct {
		count     int
		spellings map[string]int
	}
	aggregates := make(map[string]*tagAggregate)
	for _, t := range tasks {
		if !matchesStatusFilter(t, statusFilter) {
			continue
		}
		for _, tag := range t.Tags {
			key := strings.ToLower(tag)
			a := aggregates[key]
			if a == nil {
				a = &tagAggregate{spellings: make(map[string]int)}
				aggregates[key] = a
			}
			a.count++
			a.spellings[tag]++
		}
	}
	tagCounts := make(map[string]int, len(aggregates))
	for _, a := range aggregates {
		display := ""
		bestCount := -1
		for spelling, count := range a.spellings {
			if count > bestCount || (count == bestCount && spelling < display) {
				display = spelling
				bestCount = count
			}
		}
		tagCounts[display] = a.count
	}

	var sortedTags []string
	if sortBy == "count" {
		sortedTags = utils.SortedKeysByValue(tagCounts)
	} else {
		sortedTags = make([]string, 0, len(tagCounts))
		for k := range tagCounts {
			sortedTags = append(sortedTags, k)
		}
		sort.Strings(sortedTags)
	}

	if jsonOutput {
		out := make([]jsonTagCount, 0, len(sortedTags))
		for _, tag := range sortedTags {
			out = append(out, jsonTagCount{Tag: tag, Count: tagCounts[tag]})
		}
		return writeJSON("tags", out)
	}

	if len(tagCounts) == 0 {
		fmt.Println("No tags found.")
		return nil
	}

	maxTagLen := 0
	for _, tag := range sortedTags {
		if len(tag) > maxTagLen {
			maxTagLen = len(tag)
		}
	}

	for _, tag := range sortedTags {
		fmt.Printf("  %-*s  %d\n", maxTagLen, tag, tagCounts[tag])
	}
	return nil
}

// cmdTop handles the 'top' command.
func cmdTop(root string, args []string, jsonOutput bool) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: top <n> [--status <status>]")
	}

	n, err := strconv.Atoi(args[0])
	if err != nil || n <= 0 {
		return fmt.Errorf("invalid count: %q (must be a positive integer)", args[0])
	}

	statusFilter := ""
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--status":
			if i+1 >= len(args) {
				return fmt.Errorf("--status requires a value")
			}
			statusFilter = args[i+1]
			i++
		default:
			return fmt.Errorf("unknown flag: %q", args[i])
		}
	}

	tasks, err := loadAllTasks(root)
	if err != nil {
		return err
	}

	// Filter and sort by priority descending
	var filtered []*task.Task
	for _, t := range tasks {
		if !matchesStatusFilter(t, statusFilter) {
			continue
		}
		filtered = append(filtered, t)
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].Priority != filtered[j].Priority {
			return filtered[i].Priority > filtered[j].Priority
		}
		return filtered[i].ID < filtered[j].ID
	})

	if n > len(filtered) {
		n = len(filtered)
	}

	if jsonOutput {
		return writeJSON("top", toJSONTasks(filtered[:n]))
	}

	if n == 0 {
		fmt.Println("No tasks found.")
		return nil
	}

	fmt.Printf("Top %d tasks by priority:\n", n)
	for i := 0; i < n; i++ {
		fmt.Printf("  %s\n", formatTaskShort(filtered[i]))
	}
	return nil
}

// cmdNext handles the 'next' command.
func cmdNext(root string, args []string, jsonOutput bool) error {
	statusFilter := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--status":
			if i+1 >= len(args) {
				return fmt.Errorf("--status requires a value")
			}
			statusFilter = args[i+1]
			i++
		default:
			return fmt.Errorf("unknown flag: %q", args[i])
		}
	}

	tasks, err := loadAllTasks(root)
	if err != nil {
		return err
	}

	// Only include upcoming tasks with a due date and matching status
	now := time.Now()
	var withDue []*task.Task
	for _, t := range tasks {
		if !matchesStatusFilter(t, statusFilter) {
			continue
		}
		if t.DueDateTime == nil || isTaskOverdue(t, now) {
			continue
		}
		withDue = append(withDue, t)
	}

	sort.Slice(withDue, func(i, j int) bool {
		return withDue[i].DueDateTime.Before(*withDue[j].DueDateTime)
	})

	if jsonOutput {
		if len(withDue) == 0 {
			return writeJSON("next", []jsonTask{})
		}
		return writeJSON("next", []jsonTask{toJSONTask(withDue[0], false)})
	}

	if len(withDue) == 0 {
		fmt.Println("No upcoming tasks with due dates.")
		return nil
	}

	fmt.Println("Next task due:")
	fmt.Printf("  %s\n", formatTaskShort(withDue[0]))
	return nil
}

// cmdOverdue handles the 'overdue' command.
func cmdOverdue(root string, cfg *config.TigoConfig, args []string, jsonOutput bool) error {
	statusFilter := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--status":
			if i+1 >= len(args) {
				return fmt.Errorf("--status requires a value")
			}
			statusFilter = args[i+1]
			i++
		default:
			return fmt.Errorf("unknown flag: %q", args[i])
		}
	}

	tasks, err := loadAllTasks(root)
	if err != nil {
		return err
	}

	now := time.Now()
	var overdue []*task.Task
	for _, t := range tasks {
		if !matchesStatusFilter(t, statusFilter) {
			continue
		}
		if t.DueDateTime == nil {
			continue
		}
		if t.DueDateTime.Before(now) {
			overdue = append(overdue, t)
		}
	}

	sort.Slice(overdue, func(i, j int) bool {
		return overdue[i].DueDateTime.Before(*overdue[j].DueDateTime)
	})

	if jsonOutput {
		return writeJSON("overdue", toJSONTasks(overdue))
	}

	if len(overdue) == 0 {
		fmt.Println("No overdue tasks.")
		return nil
	}

	fmt.Printf("%d overdue task(s):\n", len(overdue))
	for _, t := range overdue {
		fmt.Printf("  %s\n", formatTaskShort(t))
	}
	return nil
}

// cmdSearch handles the 'search' command.
func cmdSearch(root string, cfg *config.TigoConfig, args []string, jsonOutput bool) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: search <query> [--status <status>] [--limit <n>]")
	}

	query := args[0]
	statusFilter := ""
	limit := -1

	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--status":
			if i+1 >= len(args) {
				return fmt.Errorf("--status requires a value")
			}
			statusFilter = args[i+1]
			i++
		case "--limit":
			if i+1 >= len(args) {
				return fmt.Errorf("--limit requires a value")
			}
			l, err := strconv.Atoi(args[i+1])
			if err != nil || l <= 0 {
				return fmt.Errorf("invalid limit: %q", args[i+1])
			}
			limit = l
			i++
		default:
			return fmt.Errorf("unknown flag: %q", args[i])
		}
	}

	tasks, err := loadAllTasks(root)
	if err != nil {
		return err
	}

	re := utils.SearchQueryRegEx(query)
	var results []*task.Task
	for _, t := range tasks {
		if !matchesStatusFilter(t, statusFilter) {
			continue
		}
		if re.MatchString(t.ID) ||
			re.MatchString(t.Title) ||
			re.MatchString(t.Description) ||
			re.MatchString(strings.Join(t.Tags, " ")) {
			results = append(results, t)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].ID < results[j].ID
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	if jsonOutput {
		return writeJSON("search", toJSONTasks(results))
	}
	if len(results) == 0 {
		fmt.Println("No matching tasks found.")
		return nil
	}
	for _, t := range results {
		fmt.Println(formatTaskShort(t))
	}
	return nil
}

// cmdStats handles the 'stats' command.
func cmdStats(root string, args []string, jsonOutput bool) error {
	tasks, err := loadAllTasks(root)
	if err != nil {
		return err
	}

	total := len(tasks)
	openCount := 0
	closedCount := 0
	otherCount := 0
	overdueCount := 0
	now := time.Now()

	for _, t := range tasks {
		switch t.Status {
		case "OPEN":
			openCount++
		case "CLOSED":
			closedCount++
		default:
			otherCount++
		}
		if t.Status != "CLOSED" && isTaskOverdue(t, now) {
			overdueCount++
		}
	}

	if jsonOutput {
		return writeJSON("stats", jsonStats{
			Total:   total,
			Open:    openCount,
			Closed:  closedCount,
			Other:   otherCount,
			Overdue: overdueCount,
		})
	}

	fmt.Printf("Total tasks:  %d\n", total)
	fmt.Printf("Open:         %d\n", openCount)
	fmt.Printf("Closed:       %d\n", closedCount)
	fmt.Printf("Other:        %d\n", otherCount)
	fmt.Printf("Overdue:      %d\n", overdueCount)
	return nil
}
