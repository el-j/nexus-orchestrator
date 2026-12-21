package mcp

// ----- Task Schema Definitions -----

// taskToolDefs lists the task tools for tools/list.
func taskToolDefs() []toolDef {
	return []toolDef{
		{
			Name:        "submit_task",
			Description: "Submit a new code-generation task to the orchestrator.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath":         {Type: "string", Description: "Absolute path to the project root."},
					"workspaceId":         {Type: "string", Description: "Optional workspace ID; projectPath is relative to it."},
					"targetFile":          {Type: "string", Description: "Relative path of the file to write."},
					"instruction":         {Type: "string", Description: "What the model should do."},
					"contextFiles":        {Type: "array", Description: "Relative paths to include as context.", Items: &propertyItems{Type: "string"}},
					"command":             {Type: "string", Description: "plan, execute or auto (default auto)."},
					"verificationCommand": {Type: "string", Description: "Command that verifies the output; a failure triggers self-healing (optional)."},
					"maxCorrectionTurns":  {Type: "integer", Description: "Max self-healing attempts (default 2)."},
					"agentic":             {Type: "boolean", Description: "Multi-turn tool loop: reads and writes files, re-verifies (optional)."},
					"maxAgentTurns":       {Type: "integer", Description: "Max model turns for an agentic task (default 8, max 25)."},
					"captureOutput":       {Type: "boolean", Description: "Keep the final single-shot output for get_task_output (max 1 MiB)."},
					"idempotencyKey":      {Type: "string", Description: "Optional client key (1-128 chars) for safe retries."},
					"providerName":        {Type: "string", Description: "Lock routing to this provider."},
					"providerHint":        {Type: "string", Description: "Preferred provider (optional)."},
					"modelId":             {Type: "string", Description: "Required model."},
					"role":                {Type: "string", Description: "Routing tier: architect, techlead, coder, tester or linter."},
					"priority":            {Type: "integer", Description: "Priority 1=high, 2=medium, 3=low (default 2)."},
					"tags":                {Type: "array", Description: "Labels.", Items: &propertyItems{Type: "string"}},
				},
				Required: []string{"projectPath", "instruction"},
			},
		},
		{
			Name:        "get_task_by_key",
			Description: "Resolve a submit_task or promote_task outcome by its live daemon-wide idempotency key.",
			InputSchema: inputSchema{
				Type:       "object",
				Properties: map[string]property{"idempotencyKey": {Type: "string", Description: "The 1-128 character client key used on submit_task or promote_task."}},
				Required:   []string{"idempotencyKey"},
			},
		},
		{
			Name:        "get_task",
			Description: "Get a task's status and logs by ID (result content: get_task_output).",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"id":           {Type: "string", Description: "Task ID returned by submit_task."},
					"compact":      {Type: "boolean", Description: "Return a lightweight summary."},
					"truncateLogs": {Type: "integer", Description: "Truncate the logs output to this maximum number of characters."},
				},
				Required: []string{"id"},
			},
		},
		{
			Name:        "get_queue",
			Description: "List all tasks currently in the queue, optionally filtered by project.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath": {Type: "string", Description: "Optional absolute path to filter tasks by project."},
					"compact":     {Type: "boolean", Description: "Return lightweight summaries."},
					"limit":       {Type: "integer", Description: "Maximum number of queued tasks to return."},
				},
			},
		},
		{
			Name:        "get_missions",
			Description: "List the tasks being worked on right now with their live progress: provider and why, agent turn, latest step, verification state and the tail of the output.",
			InputSchema: inputSchema{Type: "object", Properties: map[string]property{}},
		},
		{
			Name:        "get_all_tasks",
			Description: "Return every task regardless of status, optionally filtered by project.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath": {Type: "string", Description: "Optional absolute path to filter tasks by project."},
					"compact":     {Type: "boolean", Description: "Return lightweight summaries."},
					"limit":       {Type: "integer", Description: "Maximum number of tasks to return."},
				},
			},
		},
		{
			Name:        "cancel_task",
			Description: "Cancel a pending task by ID.",
			InputSchema: inputSchema{
				Type:       "object",
				Properties: map[string]property{"id": {Type: "string", Description: "Task ID to cancel."}},
				Required:   []string{"id"},
			},
		},
		{
			Name:        "create_draft",
			Description: "Create a draft idea for a project without entering the execution queue.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath":  {Type: "string", Description: "Absolute path to the project."},
					"workspaceId":  {Type: "string", Description: "Optional workspace ID; projectPath is relative to it."},
					"instruction":  {Type: "string", Description: "What the task should do."},
					"targetFile":   {Type: "string", Description: "File to write (optional)."},
					"providerName": {Type: "string", Description: "Lock routing to this provider."},
					"providerHint": {Type: "string", Description: "Preferred provider (optional)."},
					"modelId":      {Type: "string", Description: "Required model."},
					"role":         {Type: "string", Description: "Routing tier: architect, techlead, coder, tester or linter."},
					"priority":     {Type: "integer", Description: "Priority 1=high, 2=medium, 3=low (default 2)."},
					"tags":         {Type: "array", Description: "Labels.", Items: &propertyItems{Type: "string"}},
				},
				Required: []string{"projectPath", "instruction"},
			},
		},
		{
			Name:        "get_backlog",
			Description: "List draft and backlog items for a project, ordered by priority.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath": {Type: "string", Description: "Absolute path to the project."},
					"compact":     {Type: "boolean", Description: "Return lightweight summaries."},
					"limit":       {Type: "integer", Description: "Maximum number of backlog drafts to return."},
				},
				Required: []string{"projectPath"},
			},
		},
		{
			Name:        "promote_task",
			Description: "Promote a draft or backlog task to the execution queue.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"id":             {Type: "string", Description: "Task ID to promote."},
					"idempotencyKey": {Type: "string", Description: "Optional client key (1-128 chars) for safe retries."},
				},
				Required: []string{"id"},
			},
		},
		{
			Name:        "update_task",
			Description: "Update a task's mutable fields.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"id":           {Type: "string", Description: "Task ID to update."},
					"instruction":  {Type: "string", Description: "Updated instruction."},
					"targetFile":   {Type: "string", Description: "Updated target file."},
					"priority":     {Type: "integer", Description: "Updated priority."},
					"providerName": {Type: "string", Description: "Updated provider name."},
					"providerHint": {Type: "string", Description: "Updated provider hint."},
					"modelId":      {Type: "string", Description: "Updated model ID."},
					"status":       {Type: "string", Description: "Updated status (DRAFT or BACKLOG)."},
					"tags":         {Type: "array", Description: "Updated tags.", Items: &propertyItems{Type: "string"}},
				},
				Required: []string{"id"},
			},
		},
	}
}
