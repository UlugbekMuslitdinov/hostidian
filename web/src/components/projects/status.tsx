import {
  Circle,
  CircleAlert,
  CircleCheck,
  CircleDot,
  CircleX,
  FolderKanban,
  Milestone,
  SquareCheckBig,
  type LucideIcon,
} from "lucide-react";
import type { Schemas } from "@hostidian/api-types";
import { cn } from "@/lib/utils";

export type PageKind = NonNullable<Schemas["PageKind"]>;
export type TaskStatus = NonNullable<Schemas["TaskStatus"]>;
export type ProgressStatus = Schemas["ProgressStatus"];
/** What the "Add property" menu offers: a page is a project, a milestone or a task (conventions §15). */
export type PropertyType = PageKind | "task";

interface StatusMeta {
  label: string;
  icon: LucideIcon;
  className: string;
}

export const PROPERTY_TYPES: Record<PropertyType, { label: string; icon: LucideIcon }> = {
  project: { label: "Project", icon: FolderKanban },
  milestone: { label: "Milestone", icon: Milestone },
  task: { label: "Task", icon: SquareCheckBig },
};

export const TASK_STATUSES: Record<TaskStatus, StatusMeta> = {
  todo: { label: "Todo", icon: Circle, className: "text-muted-foreground" },
  in_progress: { label: "In progress", icon: CircleDot, className: "text-warning" },
  done: { label: "Done", icon: CircleCheck, className: "text-success" },
  canceled: { label: "Canceled", icon: CircleX, className: "text-muted-foreground" },
};

export const PROGRESS_STATUSES: Record<ProgressStatus, StatusMeta & { badge: "outline" | "primary" | "success" | "destructive" }> = {
  planned: { label: "Planned", icon: Circle, className: "text-muted-foreground", badge: "outline" },
  in_progress: { label: "In progress", icon: CircleDot, className: "text-primary dark:text-ring", badge: "primary" },
  done: { label: "Done", icon: CircleCheck, className: "text-success", badge: "success" },
  overdue: { label: "Overdue", icon: CircleAlert, className: "text-destructive", badge: "destructive" },
};

/** A colored status glyph; decorative, since a text label always sits next to it (or is given as `label`). */
export function StatusIcon({ meta, label, className }: { meta: StatusMeta; label?: string; className?: string }) {
  const Icon = meta.icon;
  return (
    <Icon
      className={cn("size-4 shrink-0", meta.className, className)}
      aria-hidden={label ? undefined : true}
      aria-label={label}
      role={label ? "img" : undefined}
    />
  );
}
