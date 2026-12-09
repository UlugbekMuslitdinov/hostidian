import { fireEvent, screen, within } from "@testing-library/react";
import type { ReactElement } from "react";
import { describe, expect, it } from "vitest";
import { AppUIProvider } from "@/components/layout/app-ui";
import { errorResponse, jsonResponse, routeFetch } from "@/test/fetch-mock";
import { renderWithApp as renderBase } from "@/test/render";
import { ProjectsView } from "./projects-view";

const renderWithApp = (ui: ReactElement) =>
  renderBase(ui, { wrap: (children) => <AppUIProvider>{children}</AppUIProvider> });

const acme = { id: "ws-1", name: "Acme", slug: "acme", icon: null, createdAt: "2026-01-01T00:00:00Z" };
const home = { id: "ws-2", name: "Personal", slug: "personal", icon: null, createdAt: "2026-01-01T00:00:00Z" };
const tasks = (done: number, total: number) => ({ total, todo: total - done, inProgress: 0, done });

const project = (overrides: Record<string, unknown>) => ({
  id: "p-1",
  title: "Launch",
  icon: null,
  targetDate: null,
  workspace: acme,
  memberCount: 3,
  status: "in_progress",
  tasks: tasks(3, 10),
  milestones: [],
  updatedAt: "2026-12-01T00:00:00Z",
  ...overrides,
});

describe("ProjectsView", () => {
  it("groups projects by workspace with progress, status and milestones", async () => {
    routeFetch({
      "GET /projects": () =>
        jsonResponse([
          project({
            targetDate: "2026-12-31",
            milestones: [
              { id: "m-1", title: "Beta", icon: null, targetDate: "2026-11-01", status: "overdue", tasks: tasks(1, 4) },
              { id: "m-2", title: "GA", icon: null, targetDate: null, status: "planned", tasks: tasks(0, 0) },
            ],
          }),
          project({ id: "p-2", title: "Garden", workspace: home, memberCount: 1, status: "planned", tasks: tasks(0, 0) }),
        ]),
    });
    renderWithApp(<ProjectsView />);

    const shared = await screen.findByRole("region", { name: "Acme" });
    expect(shared).toHaveTextContent("Shared · 3 members");
    const launch = within(shared).getByRole("article", { name: "Launch" });
    expect(within(launch).getByRole("link", { name: "Launch" })).toHaveAttribute("href", "/w/acme/p/p-1");
    expect(launch).toHaveTextContent("In progress");
    expect(launch).toHaveTextContent("3 / 10");
    expect(launch).toHaveTextContent("30%");
    expect(launch).toHaveTextContent("Dec 31, 2026");
    const bar = within(launch).getByRole("progressbar", { name: "Launch progress" });
    expect(bar).toHaveAttribute("aria-valuenow", "30");
    expect(bar).toHaveAttribute("aria-valuetext", "30%, 3 of 10 tasks done");

    const milestones = within(launch).getAllByRole("listitem");
    expect(milestones).toHaveLength(2);
    expect(milestones[0]).toHaveTextContent("Beta");
    expect(within(milestones[0]!).getByRole("img", { name: "Overdue" })).toBeInTheDocument();
    expect(milestones[0]).toHaveTextContent("1 / 4");
    expect(milestones[0]).toHaveTextContent("25%");
    expect(milestones[1]).toHaveTextContent("0 / 0");
    expect(milestones[1]).not.toHaveTextContent("%");

    const personal = screen.getByRole("region", { name: "Personal" });
    expect(personal).toHaveTextContent("Only you");
    const garden = within(personal).getByRole("article", { name: "Garden" });
    expect(garden).toHaveTextContent("Planned");
    expect(garden).toHaveTextContent("0 / 0");
    expect(garden).not.toHaveTextContent("%");
    expect(within(garden).getByRole("progressbar")).toHaveAttribute("aria-valuetext", "No tasks yet");
  });

  it("explains how to make a project when there are none", async () => {
    routeFetch({ "GET /projects": () => jsonResponse([]) });
    renderWithApp(<ProjectsView />);
    expect(await screen.findByText("No projects yet")).toBeInTheDocument();
    expect(screen.getByText(/choose Add property → Project/)).toBeInTheDocument();
  });

  it("shows the error and retries", async () => {
    let fail = true;
    routeFetch({
      "GET /projects": () => (fail ? errorResponse(500, "internal", "Something broke") : jsonResponse([project({})])),
    });
    renderWithApp(<ProjectsView />);
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    fail = false;
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByRole("article", { name: "Launch" })).toBeInTheDocument();
  });
});
