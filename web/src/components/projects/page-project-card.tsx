"use client";

import { useQuery } from "@tanstack/react-query";
import { projectsOptions } from "@/lib/api/queries";
import { ProjectCard } from "./project-card";

/** The project's own card on its page, from the shared `GET /projects` data; hidden until it is there. */
export function PageProjectCard({ pageId }: { pageId: string }) {
  const project = useQuery({ ...projectsOptions(), select: (list) => list.find((p) => p.id === pageId) }).data;
  if (!project) return null;
  return <ProjectCard project={project} className="my-3 rounded-xl border" />;
}
