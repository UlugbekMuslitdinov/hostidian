-- Projects overview (conventions §15): one query per workspace.
--
-- The walk goes down the whole live tree from the roots, regardless of visibility, so "nearest project /
-- milestone ancestor" means the same thing for every caller; visibility (effective_page_roles) then decides
-- which projects, milestones and tasks are returned and counted. A nested project resets both ancestors; a
-- milestone only counts below a project.
-- Returns the visible projects and the visible milestones inside a project, with their task counts. Projects
-- come first (by title), then milestones (by target date, undated last, then tree position).
-- name: ListProjectNodes :many
WITH RECURSIVE roles AS MATERIALIZED (
    SELECT r.page_id::uuid AS page_id
    FROM effective_page_roles(@workspace_id::uuid, @user_id::uuid) AS r(page_id, role_rank)
    WHERE r.role_rank >= 1
),
walk AS (
    SELECT p.id,
           CASE WHEN p.kind = 'project' THEN p.id END AS project_id,
           NULL::uuid AS milestone_id
    FROM pages p
    WHERE p.workspace_id = @workspace_id AND p.parent_id IS NULL AND p.archived_at IS NULL
    UNION ALL
    SELECT c.id,
           CASE WHEN c.kind = 'project' THEN c.id ELSE w.project_id END,
           CASE WHEN c.kind = 'project' THEN NULL
                WHEN c.kind = 'milestone' AND w.project_id IS NOT NULL THEN c.id
                ELSE w.milestone_id END
    FROM pages c
    JOIN walk w ON c.parent_id = w.id
    WHERE c.archived_at IS NULL
),
tasks AS (
    SELECT w.project_id, w.milestone_id,
           COALESCE(p.task_status, CASE l.base_state WHEN 'open' THEN 'todo' WHEN 'closed' THEN 'done' END) AS status
    FROM walk w
    JOIN pages p ON p.id = w.id
    JOIN roles r ON r.page_id = w.id
    LEFT JOIN github_issue_links l ON l.page_id = w.id
    WHERE w.project_id IS NOT NULL AND p.kind IS NULL
),
counts AS (
    SELECT x.node_id,
           count(*) FILTER (WHERE x.status = 'todo')        AS todo,
           count(*) FILTER (WHERE x.status = 'in_progress') AS in_progress,
           count(*) FILTER (WHERE x.status = 'done')        AS done
    FROM (
        SELECT t.project_id AS node_id, t.status FROM tasks t WHERE t.status IS NOT NULL
        UNION ALL
        SELECT t.milestone_id, t.status FROM tasks t WHERE t.status IS NOT NULL AND t.milestone_id IS NOT NULL
    ) x
    GROUP BY x.node_id
)
SELECT p.id, p.kind::text AS kind, w.project_id::uuid AS project_id, p.title, p.icon, p.target_date, p.updated_at,
       COALESCE(c.todo, 0)::int        AS todo,
       COALESCE(c.in_progress, 0)::int AS in_progress,
       COALESCE(c.done, 0)::int        AS done
FROM walk w
JOIN pages p ON p.id = w.id
JOIN roles r ON r.page_id = w.id
LEFT JOIN counts c ON c.node_id = w.id
WHERE p.kind = 'project' OR (p.kind = 'milestone' AND w.project_id IS NOT NULL)
ORDER BY p.kind DESC, CASE WHEN p.kind = 'project' THEN p.title END, p.target_date NULLS LAST, p.position COLLATE "C", p.id;
