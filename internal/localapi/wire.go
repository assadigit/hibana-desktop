package localapi

// wire.go — the Lane B wire shapes: Go structs whose JSON field order and
// key set mirror the server's serialized rows EXACTLY (the driver emits
// SELECT * columns in table order; the samples in docs/desktop/samples
// pin the shape). The differential harness deep-compares parsed JSON
// (objects unordered, arrays ordered), but keeping the column order makes
// byte-level eyeballing honest too.
//
// Sources: hibana-source src/types.ts row types + the routes' SQL
// (projects/index.ts:102 list, devboard/board.ts:30 board) at the SYNC_REF
// pin — the shapes are identical at the island pin (verified by diff, S15;
// the pins' drift is all write-path).

// projectWire is one GET /api/projects row: a FULL projects row plus the
// route's appended tags array (loadTags' TagRow list — empty array, never
// null: `tagsMap.get(p.id) ?? []`).
type projectWire struct {
	ID               string  `json:"id"`
	UserID           string  `json:"user_id"`
	Title            string  `json:"title"`
	Description      string  `json:"description"`
	Type             string  `json:"type"`
	Status           string  `json:"status"`
	SortOrder        int64   `json:"sort_order"`
	LatestNote       string  `json:"latest_note"`
	ProgressPercent  *int64  `json:"progress_percent"`
	ArchivedState    *string `json:"archived_state"`
	ClientName       *string `json:"client_name"`
	DueDate          *string `json:"due_date"`
	RemindersEnabled int64   `json:"reminders_enabled"`
	FolderID         *string `json:"folder_id"`
	LogoPath         *string `json:"logo_path"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
	DeletedAt        *string `json:"deleted_at"`
	PinnedAt         *string `json:"pinned_at"`
	CoverShotID      *string `json:"cover_shot_id"`
	// P&T D1: the 0079 column rides the SELECT * order LAST, before the
	// route's appended tags array (the spread `...p` emits it exactly there).
	LastCheckedAt *string   `json:"last_checked_at"`
	Tags          []tagWire `json:"tags"`
}

// tagWire is one tags row (the user's label library).
type tagWire struct {
	ID         string `json:"id"`
	UserID     string `json:"user_id"`
	Name       string `json:"name"`
	Color      string `json:"color"`
	UsageCount int64  `json:"usage_count"`
	CreatedAt  string `json:"created_at"`
}

// taskWire is one board task row: the dev_tasks columns plus the two
// computed joins (tags = the GROUP_CONCAT of linked tag ids, split; the
// pinned-screenshot count) plus the server-computed effective-deadline
// triple (boardTaskRows — S241). The mirror STORES the triple as NULL on
// every delta upsert (decision 57); Lane B re-derives it at read time
// (effectiveDeadlineOf, the same precedence the server runs).
type taskWire struct {
	ID         string  `json:"id"`
	ProjectID  string  `json:"project_id"`
	Title      string  `json:"title"`
	Status     string  `json:"status"`
	Priority   string  `json:"priority"`
	CategoryID *string `json:"category_id"`
	SprintID   *string `json:"sprint_id"`
	SortOrder  int64   `json:"sort_order"`
	CreatedAt  string  `json:"created_at"`
	DoneAt     *string `json:"done_at"`
	StartAt    *string `json:"start_at"`
	EndAt      *string `json:"end_at"`
	SearchTags string  `json:"search_tags"`
	UpdatedAt  *string `json:"updated_at"`
	DueAt      *string `json:"due_at"`
	DueOrigin  *string `json:"due_origin_at"`

	Tags      []string `json:"tags"`       // linked tag ids, GROUP_CONCAT order
	ShotCount int64    `json:"shot_count"` // screenshots pinned to this task

	EffectiveDueAt     *string `json:"effective_due_at"`
	EffectiveDueSource *string `json:"effective_due_source"` // "task" | "sprint" | null
	EffectiveDueOrigin *string `json:"effective_due_origin_at"`
}

// sprintWire is one sprints row (the board's FULL rows; the ?lean=1 variant
// is sprintLeanWire).
type sprintWire struct {
	ID          string  `json:"id"`
	ProjectID   string  `json:"project_id"`
	Name        string  `json:"name"`
	StartedAt   string  `json:"started_at"`
	EndedAt     *string `json:"ended_at"`
	CreatedAt   string  `json:"created_at"`
	IsDraft     int64   `json:"is_draft"`
	Version     *string `json:"version"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
	Emoji       *string `json:"emoji"`
	DueAt       *string `json:"due_at"`
	DueOrigin   *string `json:"due_origin_at"`
	UpdatedAt   *string `json:"updated_at"`
	StrategyID  *string `json:"strategy_id"`
}

// sprintLeanWire is the ?lean=1 board's sprint row: description omitted,
// doc_checked added (leanSprintRows — the ☑ grammar: lines starting
// "- [x] ", the sprint page's own chip stat).
type sprintLeanWire struct {
	ID         string  `json:"id"`
	ProjectID  string  `json:"project_id"`
	Name       string  `json:"name"`
	StartedAt  string  `json:"started_at"`
	EndedAt    *string `json:"ended_at"`
	CreatedAt  string  `json:"created_at"`
	IsDraft    int64   `json:"is_draft"`
	Version    *string `json:"version"`
	Status     *string `json:"status"`
	Emoji      *string `json:"emoji"`
	DueAt      *string `json:"due_at"`
	DueOrigin  *string `json:"due_origin_at"`
	UpdatedAt  *string `json:"updated_at"`
	StrategyID *string `json:"strategy_id"`
	DocChecked int     `json:"doc_checked"`
}

// strategyWire is one strategies row (the board's 8th key, S250).
type strategyWire struct {
	ID          string  `json:"id"`
	ProjectID   string  `json:"project_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Priority    string  `json:"priority"`
	Status      string  `json:"status"`
	Emoji       *string `json:"emoji"`
	SortOrder   int64   `json:"sort_order"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   *string `json:"updated_at"`
}

// categoryWire is one categoriesForProject row: the categories columns plus
// the derived enabled (0/1 — archived rows stay in the payload with enabled
// 0; project-attached or task-referenced only, lib/categories.ts:71).
type categoryWire struct {
	ID         string `json:"id"`
	UserID     string `json:"user_id"`
	Name       string `json:"name"`
	ColorFill  string `json:"color_fill"`
	ColorText  string `json:"color_text"`
	IsArchived int64  `json:"is_archived"`
	CreatedAt  string `json:"created_at"`
	Enabled    int64  `json:"enabled"`
}

// taskTagWire is one flat per-project label join row
// (taskTagsForProject — {task_id, id, name, color}, ordered by tag name).
type taskTagWire struct {
	TaskID string `json:"task_id"`
	ID     string `json:"id"`
	Name   string `json:"name"`
	Color  string `json:"color"`
}

// taskDepWire is one flat blocker→blocked edge (taskDepsForProject).
type taskDepWire struct {
	BlockerTaskID string `json:"blocker_task_id"`
	BlockedTaskID string `json:"blocked_task_id"`
}

// boardProject is the board payload's trimmed project header (the 4-field
// shape board.ts answers — never the full row).
type boardProject struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Status string  `json:"status"`
	Type   *string `json:"type"` // nullable on the server's row (type TEXT NULL in the wild)
}

// boardResponse is the eight-key board payload (board.ts:106-121).
type boardResponse struct {
	Project    boardProject   `json:"project"`
	Tasks      []taskWire     `json:"tasks"`
	Categories []categoryWire `json:"categories"`
	Sprints    []sprintWire   `json:"sprints"`
	Tags       []tagWire      `json:"tags"`
	Strategies []strategyWire `json:"strategies"`
	TaskTags   []taskTagWire  `json:"task_tags"`
	TaskDeps   []taskDepWire  `json:"task_deps"`
}

// boardResponseLean is the ?lean=1 variant — every key the same except the
// sprints ride the diet rows (BE-3).
type boardResponseLean struct {
	Project    boardProject     `json:"project"`
	Tasks      []taskWire       `json:"tasks"`
	Categories []categoryWire   `json:"categories"`
	Sprints    []sprintLeanWire `json:"sprints"`
	Tags       []tagWire        `json:"tags"`
	Strategies []strategyWire   `json:"strategies"`
	TaskTags   []taskTagWire    `json:"task_tags"`
	TaskDeps   []taskDepWire    `json:"task_deps"`
}

// projectsListResponse is the JSON arm of GET /api/projects.
type projectsListResponse struct {
	Projects []projectWire `json:"projects"`
}
