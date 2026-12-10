import { useQuery } from "@tanstack/react-query";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { PageDetail, PageSummary } from "@hostidian/api-types";
import { usePageActions } from "@/hooks/use-page-actions";
import { qk } from "@/lib/api/keys";
import { makePage } from "@/test/factories";
import { jsonResponse, routeFetch } from "@/test/fetch-mock";
import { makeTestQueryClient, renderWithApp } from "@/test/render";
import { PageTitleBlock } from "./page-title-block";

/** The title block wired like PageView: edits go through the real offline-capable updatePageMeta mutation. */
function Harness({ pageId, editable }: { pageId: string; editable: boolean }) {
  const actions = usePageActions();
  const page = useQuery<PageDetail>({ queryKey: qk.page(pageId), enabled: false }).data!.page;
  return (
    <PageTitleBlock
      page={page}
      editable={editable}
      onSaveTitle={() => {}}
      onChangeIcon={() => {}}
      onChangeCover={() => {}}
      onChangeProperties={(patch) => actions.updateMeta(page.id, patch)}
    />
  );
}

function setup(overrides: Partial<PageSummary>, editable = true) {
  const page = makePage({ id: "p-1", title: "Launch", ...overrides });
  const bodies: unknown[] = [];
  routeFetch({
    "PATCH /pages/p-1": async (request) => {
      const body = (await request.json()) as Partial<PageSummary>;
      bodies.push(body);
      return jsonResponse({ ...page, ...body });
    },
    "GET /workspaces/ws-1/pages": () => jsonResponse([page]),
    "GET /workspaces/ws-1/favorites": () => jsonResponse([]),
    "GET /workspaces/ws-1/trash": () => jsonResponse([]),
    "GET /workspaces/ws-1/recent": () => jsonResponse([]),
  });
  const qc = makeTestQueryClient();
  qc.setQueryData<PageDetail>(qk.page("p-1"), { page, breadcrumbs: [], isFavorite: false });
  renderWithApp(<Harness pageId="p-1" editable={editable} />, { qc });
  return bodies;
}

const openMenu = (name: string | RegExp) => fireEvent.keyDown(screen.getByRole("button", { name }), { key: "Enter" });

describe("page properties", () => {
  it("marks a plain page as a task", async () => {
    const bodies = setup({});
    expect(screen.queryByRole("group", { name: "Page properties" })).not.toBeInTheDocument();
    openMenu("Add property");
    fireEvent.click(await screen.findByRole("menuitem", { name: "Task" }));
    await waitFor(() => expect(bodies).toEqual([{ taskStatus: "todo" }]));
    // Optimistic: the row shows up right away with the status picker.
    expect(screen.getByRole("button", { name: "Status: Todo" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add property" })).not.toBeInTheDocument();
  });

  it("changes a task's status", async () => {
    const bodies = setup({ taskStatus: "todo" });
    openMenu("Status: Todo");
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Done" }));
    await waitFor(() => expect(bodies).toEqual([{ taskStatus: "done" }]));
  });

  it("clears the task status when a task becomes a project", async () => {
    const bodies = setup({ taskStatus: "in_progress" });
    openMenu("Page type: Task");
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Project" }));
    await waitFor(() => expect(bodies).toEqual([{ kind: "project", taskStatus: null }]));
    expect(await screen.findByRole("button", { name: "Page type: Project" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Status/ })).not.toBeInTheDocument();
  });

  it("clears the kind when a milestone becomes a task, and removes everything", async () => {
    const bodies = setup({ kind: "milestone", targetDate: "2026-12-31" });
    openMenu("Page type: Milestone");
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Task" }));
    await waitFor(() => expect(bodies).toEqual([{ taskStatus: "todo", kind: null }]));

    openMenu("Page type: Task");
    fireEvent.click(await screen.findByRole("menuitem", { name: "Remove property" }));
    await waitFor(() => expect(bodies[1]).toEqual({ taskStatus: null, targetDate: null }));
    expect(screen.queryByRole("group", { name: "Page properties" })).not.toBeInTheDocument();
  });

  it("sets and clears the target date", async () => {
    const bodies = setup({ kind: "project" });
    const input = screen.getByLabelText("Target date");
    fireEvent.change(input, { target: { value: "2027-01-15" } });
    fireEvent.blur(input);
    await waitFor(() => expect(bodies).toEqual([{ targetDate: "2027-01-15" }]));

    fireEvent.click(await screen.findByRole("button", { name: "Clear target date" }));
    await waitFor(() => expect(bodies[1]).toEqual({ targetDate: null }));
    expect(screen.getByLabelText("Target date")).toHaveValue("");
  });

  it("is read-only for viewers", () => {
    setup({ taskStatus: "in_progress", targetDate: "2026-12-31", role: "view" }, false);
    const row = screen.getByRole("group", { name: "Page properties" });
    expect(row).toHaveTextContent("Task");
    expect(row).toHaveTextContent("In progress");
    expect(row).toHaveTextContent(/Target Dec 31, 2026/);
    expect(screen.queryAllByRole("button")).toHaveLength(0);
    expect(screen.queryByLabelText("Target date")).not.toBeInTheDocument();
  });

  it("shows nothing to viewers of a plain page", () => {
    setup({ role: "view" }, false);
    expect(screen.queryByRole("group", { name: "Page properties" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Add property" })).not.toBeInTheDocument();
  });
});
