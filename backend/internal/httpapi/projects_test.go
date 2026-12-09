package httpapi_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// child creates a page below parent (nil = top level) with the given PATCH-able properties.
func (c *client) child(ws uuid.UUID, parent *uuid.UUID, title string, props map[string]any) uuid.UUID {
	c.e.t.Helper()
	id := c.page(ws, title, parent)
	if len(props) > 0 {
		c.mustStatus(c.patch(pp(id), props), 200)
	}
	return id
}

func errDetails(t *testing.T, r *resp) map[string]string {
	t.Helper()
	var env struct {
		Error struct {
			Code    string            `json:"code"`
			Details map[string]string `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.body, &env); err != nil || env.Error.Code != "validation_failed" {
		t.Fatalf("not a validation error (%d): %s", r.status, r.body)
	}
	return env.Error.Details
}

func TestPagePropertiesPatch(t *testing.T) {
	e := newEnv(t)
	admin, ws := e.setupAdmin()
	bob, bobID := e.newUser(admin, ws, "member", "Bob")
	page := admin.page(ws, "Write docs", nil)

	events := admin.subscribe(ws)
	r := bob.mustStatus(bob.patch(pp(page), map[string]any{"taskStatus": "in_progress", "targetDate": "2026-12-31"}), 200).m()
	if r["taskStatus"] != "in_progress" || r["targetDate"] != "2026-12-31" || r["kind"] != nil {
		t.Fatalf("patched = %v", r)
	}
	ev := events.expect("page.updated")
	if ev.Data["taskStatus"] != "in_progress" || ev.Data["targetDate"] != "2026-12-31" || ev.ActorID != bobID.String() {
		t.Fatalf("event = %+v", ev)
	}
	var editor uuid.UUID
	_ = e.pool.QueryRow(ctx(), "SELECT last_edited_by FROM pages WHERE id = $1", page).Scan(&editor)
	if editor != bobID {
		t.Fatalf("last_edited_by = %v, want Bob", editor)
	}

	// absent fields are left alone; null clears; listings carry the fields
	r = bob.mustStatus(bob.patch(pp(page), map[string]any{"title": "Write the docs"}), 200).m()
	if r["taskStatus"] != "in_progress" || r["targetDate"] != "2026-12-31" {
		t.Fatalf("title change touched the properties: %v", r)
	}
	r = bob.mustStatus(bob.patch(pp(page), map[string]any{"targetDate": nil}), 200).m()
	if _, ok := r["targetDate"]; ok || r["taskStatus"] != "in_progress" {
		t.Fatalf("targetDate not cleared: %v", r)
	}
	listed := false
	for _, p := range admin.mustStatus(admin.get(wsPath(ws, "/pages")), 200).list() {
		if p["id"] == page.String() {
			listed = p["taskStatus"] == "in_progress"
		}
	}
	if !listed {
		t.Fatal("page list lacks taskStatus")
	}

	// validation: enums, dates, and kind/taskStatus exclusivity on the resulting page
	for body, field := range map[string]string{
		`{"kind":"epic"}`:             "kind",
		`{"taskStatus":"blocked"}`:    "taskStatus",
		`{"targetDate":"2026-13-01"}`: "targetDate",
		`{"targetDate":"12/01/2026"}`: "targetDate",
	} {
		if d := errDetails(t, bob.mustStatus(bob.patch(pp(page), body), 422)); d[field] == "" {
			t.Fatalf("%s: details = %v", body, d)
		}
	}
	errDetails(t, bob.mustStatus(bob.patch(pp(page), map[string]any{"kind": "project"}), 422))
	errDetails(t, bob.mustStatus(bob.patch(pp(page), map[string]any{"kind": "milestone", "taskStatus": "todo"}), 422))
	r = bob.mustStatus(bob.patch(pp(page), map[string]any{"kind": "project", "taskStatus": nil}), 200).m()
	if r["kind"] != "project" || r["taskStatus"] != nil {
		t.Fatalf("switch to project: %v", r)
	}
	r = bob.mustStatus(bob.patch(pp(page), map[string]any{"kind": nil}), 200).m()
	if r["kind"] != nil {
		t.Fatalf("kind not cleared: %v", r)
	}

	// duplicate copies the properties
	bob.mustStatus(bob.patch(pp(page), map[string]any{"kind": "milestone", "targetDate": "2027-01-15"}), 200)
	dup := bob.mustStatus(bob.post(pp(page)+"/duplicate", nil), 201).m()
	if dup["kind"] != "milestone" || dup["targetDate"] != "2027-01-15" {
		t.Fatalf("duplicate = %v", dup)
	}

	// a viewer may not change them
	private := admin.createPage(ws, map[string]any{"title": "Admin plan", "visibility": "private"})
	admin.mustStatus(admin.post(pp(private)+"/permissions", map[string]any{"userId": bobID.String(), "role": "view"}), 200)
	bob.mustStatus(bob.patch(pp(private), map[string]any{"kind": "project"}), 403)
	bob.mustStatus(bob.patch(pp(private), map[string]any{"taskStatus": "done"}), 403)
}

// linkIssue marks page as synced with a GitHub issue in the given state (conventions §14).
func (e *env) linkIssue(ws, syncUser, page uuid.UUID, number int, state string) {
	e.t.Helper()
	var conn uuid.UUID
	err := e.pool.QueryRow(ctx(), `SELECT id FROM github_connections WHERE workspace_id = $1`, ws).Scan(&conn)
	if err != nil {
		err = e.pool.QueryRow(ctx(), `INSERT INTO github_connections (workspace_id, owner, repo, token_enc, webhook_secret_enc, sync_user_id)
			VALUES ($1, 'acme', 'app', '\x00', '\x00', $2) RETURNING id`, ws, syncUser).Scan(&conn)
	}
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx(), `INSERT INTO github_issue_links (page_id, connection_id, issue_number, html_url, base_title, base_state,
			base_local_body_hash, base_remote_body_hash, remote_updated_at, synced_page_updated_at)
		VALUES ($1, $2, $3, 'https://github.com/acme/app/issues/1', 't', $4, '', '', now(), now())`, page, conn, number, state); err != nil {
		e.t.Fatal(err)
	}
}

type overview struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	TargetDate  string `json:"targetDate"`
	Status      string `json:"status"`
	MemberCount int    `json:"memberCount"`
	Workspace   struct {
		Name string `json:"name"`
	} `json:"workspace"`
	Tasks      counts `json:"tasks"`
	Milestones []struct {
		ID     string `json:"id"`
		Title  string `json:"title"`
		Status string `json:"status"`
		Tasks  counts `json:"tasks"`
	} `json:"milestones"`
}

type counts struct{ Total, Todo, InProgress, Done int }

func (c *client) projects() []overview {
	c.e.t.Helper()
	var out []overview
	c.mustStatus(c.get("/projects"), 200).json(&out)
	return out
}

func titles(list []overview) []string {
	out := []string{}
	for _, p := range list {
		out = append(out, p.Workspace.Name+"/"+p.Title)
	}
	return out
}

func TestProjectsOverviewCounting(t *testing.T) {
	e := newEnv(t)
	admin, ws := e.setupAdmin()
	adminID := admin.userID()
	todo := map[string]any{"taskStatus": "todo"}

	launch := admin.child(ws, nil, "Launch", map[string]any{"kind": "project", "targetDate": "2000-01-01"})
	m1 := admin.child(ws, &launch, "Beta", map[string]any{"kind": "milestone", "targetDate": "2999-01-01"})
	admin.child(ws, &m1, "T1", map[string]any{"taskStatus": "done"})
	admin.child(ws, &m1, "T2", map[string]any{"taskStatus": "in_progress"})
	admin.child(ws, &m1, "T3", map[string]any{"taskStatus": "canceled"})
	m2 := admin.child(ws, &launch, "Alpha", map[string]any{"kind": "milestone"}) // undated: after Beta
	admin.child(ws, &m2, "T4", todo)
	admin.child(ws, &launch, "T5", todo)
	plain := admin.child(ws, &launch, "Notes", nil)
	admin.child(ws, &plain, "T6", map[string]any{"taskStatus": "done"}) // under a plain page: still Launch's
	nested := admin.child(ws, &launch, "Backend", map[string]any{"kind": "project"})
	admin.child(ws, &nested, "T7", map[string]any{"taskStatus": "done"}) // counts for Backend only
	closed := admin.child(ws, &launch, "Issue 1", nil)
	e.linkIssue(ws, adminID, closed, 1, "closed") // NULL status + closed issue = done
	explicit := admin.child(ws, &launch, "Issue 2", todo)
	e.linkIssue(ws, adminID, explicit, 2, "closed") // explicit status wins
	archived := admin.child(ws, &m1, "Archived", map[string]any{"taskStatus": "done"})
	admin.mustStatus(admin.post(pp(archived)+"/archive", nil), 204)
	archivedProject := admin.child(ws, nil, "Old", map[string]any{"kind": "project"})
	admin.mustStatus(admin.post(pp(archivedProject)+"/archive", nil), 204)
	admin.child(ws, nil, "Stray task", todo)                                     // outside any project: not counted
	admin.child(ws, nil, "Stray milestone", map[string]any{"kind": "milestone"}) // not listed

	got := admin.projects()
	if want := []string{"Acme/Backend", "Acme/Launch"}; !equal(titles(got), want) {
		t.Fatalf("projects = %v, want %v", titles(got), want)
	}
	backend, l := got[0], got[1]
	if backend.Tasks != (counts{Total: 1, Done: 1}) || backend.Status != "done" || len(backend.Milestones) != 0 || backend.MemberCount != 1 {
		t.Fatalf("Backend = %+v", backend)
	}
	if l.Tasks != (counts{Total: 7, Todo: 3, InProgress: 1, Done: 3}) || l.Status != "overdue" || l.TargetDate != "2000-01-01" {
		t.Fatalf("Launch = %+v", l)
	}
	if len(l.Milestones) != 2 || l.Milestones[0].Title != "Beta" || l.Milestones[1].Title != "Alpha" {
		t.Fatalf("milestones = %+v", l.Milestones)
	}
	if m := l.Milestones[0]; m.Tasks != (counts{Total: 2, InProgress: 1, Done: 1}) || m.Status != "in_progress" {
		t.Fatalf("Beta = %+v", m)
	}
	if m := l.Milestones[1]; m.Tasks != (counts{Total: 1, Todo: 1}) || m.Status != "planned" {
		t.Fatalf("Alpha = %+v", m)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestProjectsOverviewPermissions(t *testing.T) {
	e := newEnv(t)
	admin, ws := e.setupAdmin()
	bob, _ := e.newUser(admin, ws, "member", "Bob")
	carol, _ := e.newUser(admin, ws, "member", "Carol")
	gina, ginaID := e.newUser(admin, ws, "guest", "Gina")

	shared := admin.child(ws, nil, "Shared", map[string]any{"kind": "project"})
	admin.child(ws, &shared, "Visible task", map[string]any{"taskStatus": "todo"})
	sub := admin.child(ws, &shared, "Sub", map[string]any{"kind": "project"})
	admin.child(ws, &sub, "Sub task", map[string]any{"taskStatus": "done"})

	// Carol's private project: hers alone (and the workspace owner's)
	secret := carol.createPage(ws, map[string]any{"title": "Secret", "visibility": "private"})
	carol.mustStatus(carol.patch(pp(secret), map[string]any{"kind": "project"}), 200)
	carol.child(ws, &secret, "Hidden task", map[string]any{"taskStatus": "done"})

	// another workspace Bob is not in
	other := uuid.MustParse(admin.mustStatus(admin.post("/workspaces", map[string]any{"name": "Zeta"}), 201).m()["workspace"].(map[string]any)["id"].(string))
	admin.child(other, nil, "Elsewhere", map[string]any{"kind": "project"})

	if got := titles(bob.projects()); !equal(got, []string{"Acme/Shared", "Acme/Sub"}) {
		t.Fatalf("Bob sees %v", got)
	}
	if got := titles(carol.projects()); !equal(got, []string{"Acme/Secret", "Acme/Shared", "Acme/Sub"}) {
		t.Fatalf("Carol sees %v", got)
	}
	all := admin.projects()
	if got := titles(all); !equal(got, []string{"Acme/Secret", "Acme/Shared", "Acme/Sub", "Zeta/Elsewhere"}) {
		t.Fatalf("admin sees %v", got)
	}
	if all[1].MemberCount != 4 || all[3].MemberCount != 1 || all[0].Tasks.Done != 1 {
		t.Fatalf("admin overview = %+v", all)
	}

	// a guest sees only what was shared with her
	if got := gina.projects(); len(got) != 0 {
		t.Fatalf("guest without grants sees %v", titles(got))
	}
	admin.mustStatus(admin.post(pp(sub)+"/permissions", map[string]any{"userId": ginaID.String(), "role": "view"}), 200)
	got := gina.projects()
	if !equal(titles(got), []string{"Acme/Sub"}) || got[0].Tasks != (counts{Total: 1, Done: 1}) {
		t.Fatalf("guest sees %+v", got)
	}
	unauth := e.client()
	unauth.mustStatus(unauth.get("/projects"), 401)
}

func TestMCPProjects(t *testing.T) {
	e, _ := mcpEnv(t)
	admin, wsA := e.setupAdmin()
	wsB := uuid.MustParse(admin.mustStatus(admin.post("/workspaces", map[string]any{"name": "Beta"}), 201).m()["workspace"].(map[string]any)["id"].(string))
	admin.child(wsB, nil, "B project", map[string]any{"kind": "project"})

	secret, _ := admin.createToken(tokenReq{"name": "ws-a", "scope": "write", "workspaceId": wsA.String()})
	ag := connectAgent(t, e, secret)

	// create and update go through the page service with the same validation as REST
	project := ag.must("create_page", map[string]any{"workspace_id": wsA.String(), "title": "Ship it", "kind": "project", "target_date": "2999-06-30"})
	projectID := project["id"].(string)
	if project["kind"] != "project" || project["targetDate"] != "2999-06-30" {
		t.Fatalf("create_page: %v", project)
	}
	task := ag.must("create_page", map[string]any{"workspace_id": wsA.String(), "title": "Task", "parent_id": projectID})["id"].(string)
	updated := ag.must("update_page", map[string]any{"page_id": task, "task_status": "in_progress"})
	if updated["taskStatus"] != "in_progress" {
		t.Fatalf("update_page: %v", updated)
	}
	var status string
	_ = e.pool.QueryRow(ctx(), "SELECT task_status FROM pages WHERE id = $1", task).Scan(&status)
	if status != "in_progress" {
		t.Fatalf("task_status in the database = %q", status)
	}
	ag.mustFail("update_page", map[string]any{"page_id": task, "task_status": "blocked"}, "validation_failed")
	ag.mustFail("update_page", map[string]any{"page_id": task, "kind": "milestone"}, "validation_failed")
	ag.mustFail("update_page", map[string]any{"page_id": task, "target_date": "tomorrow"}, "validation_failed")
	ag.mustFail("create_page", map[string]any{"workspace_id": wsA.String(), "title": "x", "kind": "project", "task_status": "todo"}, "validation_failed")

	page := ag.must("get_page", map[string]any{"page_id": task})
	if page["taskStatus"] != "in_progress" || page["kind"] != nil {
		t.Fatalf("get_page: %v", page)
	}
	list := ag.must("list_pages", map[string]any{"workspace_id": wsA.String()})
	for _, p := range list["pages"].([]any) {
		if item := p.(map[string]any); item["id"] == projectID && item["kind"] != "project" {
			t.Fatalf("list_pages item: %v", item)
		}
	}

	// list_projects: the overview, limited to the token's workspace
	out := ag.must("list_projects", nil)
	projects := out["projects"].([]any)
	if len(projects) != 1 {
		t.Fatalf("restricted list_projects = %v", out)
	}
	p := projects[0].(map[string]any)
	tasks := p["tasks"].(map[string]any)
	if p["id"] != projectID || p["status"] != "in_progress" || tasks["total"] != float64(1) || tasks["inProgress"] != float64(1) {
		t.Fatalf("project = %v", p)
	}
	ag.mustFail("list_projects", map[string]any{"workspace_id": wsB.String()}, "not_found")
	if got := ag.must("list_projects", map[string]any{"workspace_id": wsA.String()})["projects"].([]any); len(got) != 1 {
		t.Fatalf("list_projects for A = %v", got)
	}

	// "" clears
	cleared := ag.must("update_page", map[string]any{"page_id": task, "task_status": ""})
	if _, ok := cleared["taskStatus"]; ok {
		t.Fatalf("task_status not cleared: %v", cleared)
	}

	readSecret, _ := admin.createToken(tokenReq{"name": "all", "scope": "read"})
	all := connectAgent(t, e, readSecret).must("list_projects", nil)["projects"].([]any)
	if len(all) != 2 {
		t.Fatalf("unrestricted list_projects = %v", all)
	}
}
