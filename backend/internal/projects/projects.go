// Package projects builds the projects overview (conventions §15): every project the caller can view, with
// its milestones and task counts. Projects, milestones and tasks are ordinary pages; visibility comes from
// effective_page_roles inside the query.
package projects

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"hostidian/backend/internal/db/sqlcgen"
	"hostidian/backend/internal/httpapi/gen"
	"hostidian/backend/internal/pages"
	"hostidian/backend/internal/workspaces"
)

// Service answers GET /projects and MCP list_projects.
type Service struct {
	q   *sqlcgen.Queries
	now func() time.Time
}

func NewService(q *sqlcgen.Queries, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{q: q, now: now}
}

// List returns the overview across the caller's workspaces, ordered by workspace name, then project title.
// allowed (optional) narrows the workspaces, e.g. to an MCP token's workspace.
func (s *Service) List(ctx context.Context, userID uuid.UUID, allowed func(uuid.UUID) bool) ([]gen.ProjectOverview, error) {
	memberships, err := s.q.ListWorkspacesForUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}
	slices.SortStableFunc(memberships, func(a, b sqlcgen.ListWorkspacesForUserRow) int {
		return cmp.Or(cmp.Compare(a.Workspace.Name, b.Workspace.Name), slices.Compare(a.Workspace.ID[:], b.Workspace.ID[:]))
	})
	today := s.now()
	out := []gen.ProjectOverview{}
	for _, m := range memberships {
		if allowed != nil && !allowed(m.Workspace.ID) {
			continue
		}
		rows, err := s.q.ListProjectNodes(ctx, sqlcgen.ListProjectNodesParams{WorkspaceID: m.Workspace.ID, UserID: userID})
		if err != nil {
			return nil, fmt.Errorf("list projects: %w", err)
		}
		if len(rows) == 0 {
			continue
		}
		members, err := s.q.CountWorkspaceMembers(ctx, m.Workspace.ID)
		if err != nil {
			return nil, fmt.Errorf("count members: %w", err)
		}
		out = append(out, assemble(rows, workspaces.ToGen(m.Workspace), int(members), today)...)
	}
	return out, nil
}

// assemble turns the query rows (projects first, then milestones, each already ordered) into overviews.
func assemble(rows []sqlcgen.ListProjectNodesRow, ws gen.Workspace, members int, today time.Time) []gen.ProjectOverview {
	out := []gen.ProjectOverview{}
	index := map[uuid.UUID]int{}
	for _, r := range rows {
		counts := gen.TaskCounts{Todo: int(r.Todo), InProgress: int(r.InProgress), Done: int(r.Done)}
		counts.Total = counts.Todo + counts.InProgress + counts.Done
		target := pages.TargetDateOf(r.TargetDate)
		switch r.Kind {
		case string(gen.Project):
			index[r.ID] = len(out)
			out = append(out, gen.ProjectOverview{
				Id: r.ID, Title: r.Title, Icon: r.Icon, TargetDate: target, Workspace: ws, MemberCount: members,
				Status: Status(counts, target, today), Tasks: counts, Milestones: []gen.MilestoneOverview{}, UpdatedAt: r.UpdatedAt,
			})
		case string(gen.Milestone):
			i, ok := index[r.ProjectID]
			if !ok {
				continue // the project is not visible to the caller
			}
			out[i].Milestones = append(out[i].Milestones, gen.MilestoneOverview{
				Id: r.ID, Title: r.Title, Icon: r.Icon, TargetDate: target, Status: Status(counts, target, today), Tasks: counts,
			})
		}
	}
	return out
}

// Status derives a project's or milestone's progress (conventions §15), in this order: done, overdue (target
// date before today in UTC), in progress, planned.
func Status(c gen.TaskCounts, target *openapi_types.Date, now time.Time) gen.ProgressStatus {
	y, m, d := now.UTC().Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	switch {
	case c.Total > 0 && c.Done == c.Total:
		return gen.ProgressStatusDone
	case target != nil && target.Before(today):
		return gen.ProgressStatusOverdue
	case c.Done > 0 || c.InProgress > 0:
		return gen.ProgressStatusInProgress
	default:
		return gen.ProgressStatusPlanned
	}
}
