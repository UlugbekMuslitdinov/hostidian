# Projects, milestones and tasks

Track progress across everything you work on: one **Projects** page (sidebar → *Projects*) lists every project you
can see, from all your workspaces, with its share of tasks done and the status of its milestones.

## Set up a project

Projects are ordinary pages with a property, so they are shared, searched, linked and edited like any other page.

1. Open the page that describes the project and choose **Add property → Project**. Optionally set a target date.
2. Below it, mark pages as **Task** and give them a status: *Todo*, *In progress*, *Done* or *Canceled*.
3. Optional: add **Milestone** pages below the project (with a target date) and put their tasks below them.

```
Hostidian            (Project, target 2027-03-01)
├─ Spec              (plain page: not counted)
├─ Fix login bug     (Task: Done)
└─ M1 Public beta    (Milestone, target 2027-01-15)
   ├─ Billing        (Task: In progress)
   └─ Onboarding     (Task: Todo)
```

A task counts toward its nearest project above it, and toward the nearest milestone between the two. A project inside
another project counts its own tasks only. Archived pages are not counted.

**GitHub issues** synced into the project (see [github-sync.md](github-sync.md)) count as tasks automatically: open
issues as *Todo*, closed ones as *Done*. Give an issue page a status yourself to override that (for example *In
progress*). Move the repository's **GitHub: owner/repo** page under the project, or mark it as a project itself.

## Status and progress

- **Progress** = done ÷ tasks, not counting canceled ones.
- **Status** of a project or milestone, worked out automatically, in this order: *Done* (it has tasks and all are
  done), *Overdue* (the target date has passed), *In progress* (some task is done or in progress), otherwise
  *Planned*.

## Sharing

A project is shared exactly like its page. To work on a project with friends, keep it in a workspace you share with
them; keep personal projects in your own workspace or under a private page. The Projects page shows each workspace's
projects together and says whether the workspace is shared. Everyone sees only the projects and tasks they have
access to, and the counts include only those.

## Agents

Agents connected through MCP ([mcp.md](mcp.md)) can read the same overview with `list_projects` and, with a
read-and-write token, set `kind`, `task_status` and `target_date` through `create_page` / `update_page`. For example:
"mark the billing task done and tell me what is left for the beta milestone".
