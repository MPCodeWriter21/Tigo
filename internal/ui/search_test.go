package ui

import (
	"testing"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

func testSearchTasks() []*task.Task {
	due := time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC)
	return []*task.Task{
		{ID: "20260101-000001", Title: "Alpha release", Status: "OPEN", Priority: 10, Tags: []string{"release"}, Description: "ship alpha"},
		{ID: "20260101-000002", Title: "Beta bugfix", Status: "OPEN", Priority: 20, Tags: []string{"bug"}, Description: "fix beta"},
		{ID: "20260101-000003", Title: "Closed alpha", Status: "CLOSED", Priority: 30, Tags: []string{"release"}, Description: "done"},
		{ID: "20260101-000004", Title: "Regex [test]", Status: "OPEN", Priority: 40, Tags: []string{"regex"}, Description: "literal brackets", DueDate: "2030-01-02", DueDateTime: &due},
	}
}

func resetSearchState(t *testing.T) {
	t.Helper()
	oldTasks, oldAll, oldCount := tasks, allTasks, allTasksCount
	oldSelected := selectedTask
	oldQuery, oldLast := searchQuery, lastSearchQuery
	oldCfg := cfg
	t.Cleanup(func() {
		tasks, allTasks, allTasksCount = oldTasks, oldAll, oldCount
		selectedTask = oldSelected
		searchQuery, lastSearchQuery = oldQuery, oldLast
		cfg = oldCfg
	})
}

func TestLiveSearchFiltersIncrementally(t *testing.T) {
	resetSearchState(t)
	allTasks = testSearchTasks()
	allTasksCount = len(allTasks)
	cfg = config.DefaultConfig()
	selectedTask = 0

	// Simulate typing "alp" one character at a time.
	for _, q := range []string{"a", "al", "alp"} {
		searchQuery = searchQueryType{type_: normalQuery, value: q}
		if err := applyTaskFilters(); err != nil {
			t.Fatalf("applyTaskFilters(%q): %v", q, err)
		}
		if q == "alp" {
			if len(tasks) != 1 || tasks[0].Title != "Alpha release" {
				t.Fatalf("visible tasks = %+v, want only Alpha release", tasks)
			}
		}
	}
}

func TestLiveSearchMatchCounts(t *testing.T) {
	resetSearchState(t)
	allTasks = testSearchTasks()
	allTasksCount = len(allTasks)
	cfg = config.DefaultConfig()
	cfg.ShowClosed = true
	searchQuery = searchQueryType{type_: normalQuery, value: "alpha"}
	if err := applyTaskFilters(); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 {
		t.Fatalf("visible = %d, total = %d; want 2 of 4", len(tasks), allTasksCount)
	}
}

func TestSearchTagAndRegexFilters(t *testing.T) {
	resetSearchState(t)
	allTasks = testSearchTasks()
	allTasksCount = len(allTasks)
	cfg = config.DefaultConfig()

	searchQuery = searchQueryType{type_: tagQuery, value: "release"}
	if err := applyTaskFilters(); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != "20260101-000001" {
		t.Fatalf("tag filter = %+v, want only open release task", tasks)
	}

	// Regex anchors still work for normal queries.
	searchQuery = searchQueryType{type_: normalQuery, value: "^Beta"}
	if err := applyTaskFilters(); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Beta bugfix" {
		t.Fatalf("regex filter = %+v, want Beta bugfix", tasks)
	}
}

func TestSearchInvalidPatternTreatedLiterally(t *testing.T) {
	resetSearchState(t)
	allTasks = testSearchTasks()
	allTasksCount = len(allTasks)
	cfg = config.DefaultConfig()

	searchQuery = searchQueryType{type_: normalQuery, value: "["}
	if err := applyTaskFilters(); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != "20260101-000004" {
		t.Fatalf("invalid pattern filter = %+v, want Regex task", tasks)
	}
	// The query itself must remain untouched.
	if searchQuery.value != "[" {
		t.Fatalf("searchQuery = %q, want unchanged invalid pattern", searchQuery.value)
	}
}

func TestSearchClearRestoresFullList(t *testing.T) {
	resetSearchState(t)
	allTasks = testSearchTasks()
	allTasksCount = len(allTasks)
	cfg = config.DefaultConfig()

	searchQuery = searchQueryType{type_: normalQuery, value: "alpha"}
	if err := applyTaskFilters(); err != nil {
		t.Fatal(err)
	}
	rememberSearchQuery()
	searchQuery = searchQueryType{}
	if err := applyTaskFilters(); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 3 {
		t.Fatalf("visible after clear = %d, want 3 open tasks", len(tasks))
	}
	if lastSearchQuery != "alpha" {
		t.Fatalf("lastSearchQuery = %q, want alpha", lastSearchQuery)
	}
}

func TestSearchIDShowsClosedTask(t *testing.T) {
	resetSearchState(t)
	allTasks = testSearchTasks()
	allTasksCount = len(allTasks)
	cfg = config.DefaultConfig()

	searchQuery = searchQueryType{type_: normalQuery, value: "20260101-000003"}
	if err := applyTaskFilters(); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != "20260101-000003" {
		t.Fatalf("ID filter = %+v, want closed task by ID", tasks)
	}
}

func TestSearchRecallQuery(t *testing.T) {
	resetSearchState(t)
	lastSearchQuery = ""
	searchQuery = searchQueryType{type_: normalQuery, value: "first"}
	rememberSearchQuery()
	if lastSearchQuery != "first" {
		t.Fatalf("lastSearchQuery = %q, want first", lastSearchQuery)
	}
	searchQuery = searchQueryType{}
	rememberSearchQuery()
	if lastSearchQuery != "first" {
		t.Fatalf("empty query overwrote lastSearchQuery: %q", lastSearchQuery)
	}
}
