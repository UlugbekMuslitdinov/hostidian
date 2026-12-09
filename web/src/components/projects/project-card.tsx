import { CalendarDays } from "lucide-react";
import { PageIcon } from "@/components/common/page-icon";
import { Badge } from "@/components/ui/badge";
import { AppLink } from "@/lib/nav";
import { formatDay } from "@/lib/time";
import { cn, pageHref, pageTitle } from "@/lib/utils";
import type { Schemas } from "@hostidian/api-types";
import { PROGRESS_STATUSES, StatusIcon } from "./status";

export type ProjectOverview = Schemas["ProjectOverview"];
type MilestoneOverview = Schemas["MilestoneOverview"];
type TaskCounts = Schemas["TaskCounts"];

/** Done percentage, or null when there is nothing to count (conventions §15: 0 tasks = no percentage). */
export function percentDone(tasks: TaskCounts): number | null {
  return tasks.total > 0 ? Math.round((tasks.done / tasks.total) * 100) : null;
}

function Counts({ tasks, className }: { tasks: TaskCounts; className?: string }) {
  const percent = percentDone(tasks);
  return (
    <span className={cn("shrink-0 text-xs text-muted-foreground tabular-nums", className)}>
      <span aria-label={`${tasks.done} of ${tasks.total} tasks done`}>
        {tasks.done} / {tasks.total}
      </span>
      {percent !== null && <span className="ml-2 inline-block w-9 text-right text-foreground">{percent}%</span>}
    </span>
  );
}

function TargetDate({ date }: { date: string | null | undefined }) {
  if (!date) return null;
  return (
    <span className="inline-flex shrink-0 items-center gap-1 text-xs text-muted-foreground">
      <CalendarDays className="size-3.5" aria-hidden="true" />
      <span className="sr-only">Target date </span>
      {formatDay(date)}
    </span>
  );
}

function ProgressBar({ tasks, label }: { tasks: TaskCounts; label: string }) {
  const percent = percentDone(tasks);
  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent ?? 0}
      aria-valuetext={percent === null ? "No tasks yet" : `${percent}%, ${tasks.done} of ${tasks.total} tasks done`}
      className="h-1.5 w-full overflow-hidden rounded-full bg-secondary"
    >
      <div className="h-full rounded-full bg-success transition-[width]" style={{ width: `${percent ?? 0}%` }} />
    </div>
  );
}

function MilestoneRow({ milestone, workspaceSlug }: { milestone: MilestoneOverview; workspaceSlug: string }) {
  const status = PROGRESS_STATUSES[milestone.status];
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-0.5 py-1.5 pl-1 text-sm">
      <StatusIcon meta={status} label={status.label} className="size-3.5" />
      <AppLink
        href={pageHref(workspaceSlug, milestone.id)}
        className="flex min-w-0 flex-1 basis-40 items-center gap-1.5 truncate hover:underline"
      >
        <PageIcon icon={milestone.icon} className="size-3.5" />
        <span className="truncate">{pageTitle(milestone.title)}</span>
      </AppLink>
      <TargetDate date={milestone.targetDate} />
      <Counts tasks={milestone.tasks} className="w-20 text-right" />
    </li>
  );
}

/** One project: title, status, progress and its milestones. Used by the overview and on the project page. */
export function ProjectCard({ project, className }: { project: ProjectOverview; className?: string }) {
  const status = PROGRESS_STATUSES[project.status];
  const title = pageTitle(project.title);
  return (
    <article aria-label={title} className={cn("px-3.5 py-3", className)}>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
        <AppLink
          href={pageHref(project.workspace.slug, project.id)}
          className="flex min-w-0 flex-1 basis-48 items-center gap-2 font-medium hover:underline"
        >
          <PageIcon icon={project.icon} emojiClassName="text-base" />
          <span className="truncate">{title}</span>
        </AppLink>
        <Badge variant={status.badge}>
          <StatusIcon meta={status} className="text-current" /> {status.label}
        </Badge>
        <TargetDate date={project.targetDate} />
      </div>
      <div className="mt-2 flex items-center gap-3">
        <ProgressBar tasks={project.tasks} label={`${title} progress`} />
        <Counts tasks={project.tasks} />
      </div>
      {project.milestones.length > 0 && (
        <ul aria-label={`${title} milestones`} className="mt-2 border-t pt-1">
          {project.milestones.map((m) => (
            <MilestoneRow key={m.id} milestone={m} workspaceSlug={project.workspace.slug} />
          ))}
        </ul>
      )}
    </article>
  );
}
