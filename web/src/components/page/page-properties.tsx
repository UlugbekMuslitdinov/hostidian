"use client";

import { CalendarDays, ChevronDown, ListPlus, Trash2, X } from "lucide-react";
import type { ReactNode } from "react";
import { PROPERTY_TYPES, StatusIcon, TASK_STATUSES, type PropertyType, type TaskStatus } from "@/components/projects/status";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { PageMetaPatch } from "@/lib/query/mutations";
import { formatDay } from "@/lib/time";
import type { PageSummary } from "@hostidian/api-types";

export type PropertyFields = Pick<PageSummary, "kind" | "taskStatus" | "targetDate">;

const TYPES = Object.keys(PROPERTY_TYPES) as PropertyType[];
const STATUSES = Object.keys(TASK_STATUSES) as TaskStatus[];

export function propertyType(page: PropertyFields): PropertyType | null {
  return page.kind ?? (page.taskStatus ? "task" : null);
}

/**
 * The PATCH body that turns `page` into `next` (null = plain page again). `kind` and `taskStatus` are
 * exclusive on the server (422), so switching sides clears the other one in the same request.
 */
export function propertyPatch(page: PropertyFields, next: PropertyType | null): PageMetaPatch {
  if (next === "task") return { taskStatus: page.taskStatus ?? "todo", ...(page.kind ? { kind: null } : {}) };
  if (next) return { kind: next, ...(page.taskStatus ? { taskStatus: null } : {}) };
  return {
    ...(page.kind ? { kind: null } : {}),
    ...(page.taskStatus ? { taskStatus: null } : {}),
    ...(page.targetDate ? { targetDate: null } : {}),
  };
}

/** "Add property" for the title block's hover bar; only offered while the page has no type. */
export function AddPropertyMenu({ onSelect, children }: { onSelect: (type: PropertyType) => void; children: ReactNode }) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>{children}</DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-44">
        {TYPES.map((type) => {
          const { label, icon: Icon } = PROPERTY_TYPES[type];
          return (
            <DropdownMenuItem key={type} onSelect={() => onSelect(type)}>
              <Icon /> {label}
            </DropdownMenuItem>
          );
        })}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export function AddPropertyButton({ onSelect }: { onSelect: (type: PropertyType) => void }) {
  return (
    <AddPropertyMenu onSelect={onSelect}>
      <Button variant="ghost" size="sm" className="text-muted-foreground">
        <ListPlus /> Add property
      </Button>
    </AddPropertyMenu>
  );
}

const chip = "h-11 gap-1.5 px-2 font-normal md:h-7 [&_svg]:size-3.5";

/** Type chip, task status and target date under the title. Renders nothing for a plain page. */
export function PageProperties({
  page,
  editable,
  onChange,
}: {
  page: PropertyFields;
  editable: boolean;
  onChange: (patch: PageMetaPatch) => void;
}) {
  const type = propertyType(page);
  if (!type && !page.targetDate) return null;
  const typeMeta = type ? PROPERTY_TYPES[type] : null;
  const status = page.taskStatus ? TASK_STATUSES[page.taskStatus] : null;

  if (!editable) {
    return (
      <div role="group" aria-label="Page properties" className="flex flex-wrap items-center gap-x-4 gap-y-1 py-1.5 text-sm text-muted-foreground">
        {typeMeta && (
          <span className="inline-flex items-center gap-1.5">
            <typeMeta.icon className="size-3.5" aria-hidden="true" /> {typeMeta.label}
          </span>
        )}
        {status && (
          <span className="inline-flex items-center gap-1.5 text-foreground">
            <StatusIcon meta={status} className="size-3.5" /> {status.label}
          </span>
        )}
        {page.targetDate && (
          <span className="inline-flex items-center gap-1.5">
            <CalendarDays className="size-3.5" aria-hidden="true" /> Target {formatDay(page.targetDate)}
          </span>
        )}
      </div>
    );
  }

  return (
    <div role="group" aria-label="Page properties" className="flex flex-wrap items-center gap-1 py-1.5 text-sm">
      {typeMeta && type && (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="secondary" size="sm" className={chip} aria-label={`Page type: ${typeMeta.label}`}>
              <typeMeta.icon /> {typeMeta.label}
              <ChevronDown className="text-muted-foreground" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start" className="w-44">
            <DropdownMenuRadioGroup
              value={type}
              onValueChange={(next) => next !== type && onChange(propertyPatch(page, next as PropertyType))}
            >
              {TYPES.map((t) => (
                <DropdownMenuRadioItem key={t} value={t}>
                  {PROPERTY_TYPES[t].label}
                </DropdownMenuRadioItem>
              ))}
            </DropdownMenuRadioGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem variant="destructive" onSelect={() => onChange(propertyPatch(page, null))}>
              <Trash2 /> Remove property
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      )}

      {status && page.taskStatus && (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="sm" className={chip} aria-label={`Status: ${status.label}`}>
              <StatusIcon meta={status} /> {status.label}
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start" className="w-44">
            <DropdownMenuRadioGroup
              value={page.taskStatus}
              onValueChange={(next) => next !== page.taskStatus && onChange({ taskStatus: next as TaskStatus })}
            >
              {STATUSES.map((s) => (
                <DropdownMenuRadioItem key={s} value={s}>
                  <StatusIcon meta={TASK_STATUSES[s]} /> {TASK_STATUSES[s].label}
                </DropdownMenuRadioItem>
              ))}
            </DropdownMenuRadioGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      )}

      <span className="inline-flex items-center gap-0.5 text-muted-foreground">
        <CalendarDays className="ml-2 size-3.5" aria-hidden="true" />
        {/* Uncontrolled and committed on blur: typing a year digit by digit would otherwise save "0002-…" first.
            The key re-mounts it when the date changes elsewhere (another tab, a collaborator). */}
        <input
          key={page.targetDate ?? ""}
          type="date"
          aria-label="Target date"
          defaultValue={page.targetDate ?? ""}
          onBlur={(e) => {
            const next = e.currentTarget.value || null;
            if (next !== (page.targetDate ?? null)) onChange({ targetDate: next });
          }}
          className="h-11 rounded-md bg-transparent px-1.5 text-sm text-foreground outline-none hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/25 md:h-7"
        />
        {page.targetDate && (
          <Button
            variant="ghost"
            size="icon-sm"
            className="text-muted-foreground"
            aria-label="Clear target date"
            onClick={() => onChange({ targetDate: null })}
          >
            <X />
          </Button>
        )}
      </span>
    </div>
  );
}
