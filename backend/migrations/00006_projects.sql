-- +goose Up
-- +goose StatementBegin

-- Projects, milestones and tasks are ordinary pages with typed properties (docs/conventions.md §15):
--   kind        'project' | 'milestone' | NULL (a plain page)
--   task_status set = the page is a task; never on a project or milestone page
--   target_date optional due/target date for any page
-- A task counts toward its nearest project ancestor and, if it has one below that project, its nearest milestone.
ALTER TABLE pages
    ADD COLUMN kind        text CHECK (kind IN ('project', 'milestone')),
    ADD COLUMN task_status text CHECK (task_status IN ('todo', 'in_progress', 'done', 'canceled')),
    ADD COLUMN target_date date,
    ADD CONSTRAINT pages_kind_or_task CHECK (kind IS NULL OR task_status IS NULL);

CREATE INDEX pages_projects_idx ON pages (workspace_id) WHERE kind = 'project' AND archived_at IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX pages_projects_idx;
ALTER TABLE pages
    DROP CONSTRAINT pages_kind_or_task,
    DROP COLUMN target_date,
    DROP COLUMN task_status,
    DROP COLUMN kind;
-- +goose StatementEnd
