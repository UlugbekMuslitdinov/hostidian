"use client";

import { useQuery } from "@tanstack/react-query";
import { FolderKanban, Lock, Users } from "lucide-react";
import { EmptyState } from "@/components/common/empty-state";
import { FormError } from "@/components/common/form-field";
import { TopBar } from "@/components/layout/topbar";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { errorMessage } from "@/lib/api/error";
import { projectsOptions } from "@/lib/api/queries";
import { ProjectCard, type ProjectOverview } from "./project-card";

/** Projects arrive ordered by workspace name, then title; keep that order while grouping. */
function groupByWorkspace(projects: ProjectOverview[]) {
  const groups = new Map<string, ProjectOverview[]>();
  for (const p of projects) groups.set(p.workspace.id, [...(groups.get(p.workspace.id) ?? []), p]);
  return [...groups.values()];
}

function sharingHint(memberCount: number): string {
  return memberCount <= 1 ? "Only you" : `Shared · ${memberCount} members`;
}

/** `/projects`: every project the user can see, across all of their workspaces. */
export function ProjectsView() {
  useDocumentTitle("Projects");
  const query = useQuery(projectsOptions());

  return (
    <>
      <TopBar>
        <span className="px-1.5 text-[13px] font-medium">Projects</span>
      </TopBar>
      <div className="mx-auto w-full max-w-3xl px-5 pb-16 pl-[max(1.25rem,env(safe-area-inset-left))] pr-[max(1.25rem,env(safe-area-inset-right))] md:px-10">
        <div className="pt-8 pb-4 md:pt-12">
          <h1 className="text-2xl font-semibold tracking-tight">Projects</h1>
          <p className="mt-1 text-sm text-muted-foreground">Progress of your projects in every workspace.</p>
        </div>

        {query.isPending ? (
          <div className="grid gap-2" aria-busy="true" aria-label="Loading projects">
            {[0, 1, 2].map((i) => (
              <Skeleton key={i} className="h-20" />
            ))}
          </div>
        ) : query.isError ? (
          <div className="grid gap-2">
            <FormError message={errorMessage(query.error)} />
            <Button variant="outline" className="w-fit" onClick={() => void query.refetch()}>
              Try again
            </Button>
          </div>
        ) : query.data.length === 0 ? (
          <EmptyState
            icon={FolderKanban}
            title="No projects yet"
            description="Open a page, choose Add property → Project. Pages below it marked as tasks count toward its progress; pages marked Milestone group them."
            className="rounded-xl border border-dashed py-10"
          />
        ) : (
          <div className="grid gap-6">
            {groupByWorkspace(query.data).map((projects) => {
              const { workspace, memberCount } = projects[0]!;
              const headingId = `projects-ws-${workspace.id}`;
              const SharingIcon = memberCount <= 1 ? Lock : Users;
              return (
                <section key={workspace.id} aria-labelledby={headingId}>
                  <div className="mb-2 flex items-baseline gap-2 px-1">
                    <h2 id={headingId} className="truncate text-sm font-semibold">
                      {workspace.name}
                    </h2>
                    <span className="inline-flex shrink-0 items-center gap-1 text-xs text-muted-foreground">
                      <SharingIcon className="size-3" aria-hidden="true" />
                      {sharingHint(memberCount)}
                    </span>
                  </div>
                  <ul className="divide-y rounded-xl border">
                    {projects.map((project) => (
                      <li key={project.id}>
                        <ProjectCard project={project} />
                      </li>
                    ))}
                  </ul>
                </section>
              );
            })}
          </div>
        )}
      </div>
    </>
  );
}
