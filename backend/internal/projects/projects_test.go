package projects

import (
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"hostidian/backend/internal/httpapi/gen"
)

func TestStatus(t *testing.T) {
	// 23:30 in UTC-5 is already the 10th in UTC: "today" is the UTC date.
	now := time.Date(2026, 12, 9, 23, 30, 0, 0, time.FixedZone("EST", -5*3600))
	date := func(s string) *openapi_types.Date {
		d, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}
		return &openapi_types.Date{Time: d}
	}
	counts := func(todo, inProgress, done int) gen.TaskCounts {
		return gen.TaskCounts{Total: todo + inProgress + done, Todo: todo, InProgress: inProgress, Done: done}
	}
	cases := []struct {
		name   string
		counts gen.TaskCounts
		target *openapi_types.Date
		want   gen.ProgressStatus
	}{
		{"no tasks", counts(0, 0, 0), nil, gen.ProgressStatusPlanned},
		{"no tasks, past date", counts(0, 0, 0), date("2026-12-01"), gen.ProgressStatusOverdue},
		{"only todo", counts(3, 0, 0), date("2027-01-01"), gen.ProgressStatusPlanned},
		{"one in progress", counts(2, 1, 0), nil, gen.ProgressStatusInProgress},
		{"one done", counts(2, 0, 1), nil, gen.ProgressStatusInProgress},
		{"all done", counts(0, 0, 4), nil, gen.ProgressStatusDone},
		{"all done beats overdue", counts(0, 0, 4), date("2020-01-01"), gen.ProgressStatusDone},
		{"overdue beats in progress", counts(1, 1, 1), date("2026-12-09"), gen.ProgressStatusOverdue},
		{"due today (UTC) is not overdue", counts(1, 1, 0), date("2026-12-10"), gen.ProgressStatusInProgress},
		{"future date", counts(1, 0, 0), date("2026-12-11"), gen.ProgressStatusPlanned},
	}
	for _, c := range cases {
		if got := Status(c.counts, c.target, now); got != c.want {
			t.Errorf("%s: Status = %s, want %s", c.name, got, c.want)
		}
	}
}
