# Connecting AI agents (MCP)

Hostidian speaks the [Model Context Protocol](https://modelcontextprotocol.io), so agents such as Claude Code, Claude
Desktop or Cursor can search, read and edit your pages. An agent acts **as you**: it sees exactly the pages you can see
and can do at most what you can do, never more. What it writes shows up live in the editor for anyone who has the page
open, and is attributed to you ("last edited by").

- Endpoint: `<PUBLIC_URL>/api/mcp` (MCP Streamable HTTP, stateless)
- Authentication: an **access token** (`hst_…`) sent as `Authorization: Bearer hst_…`, either pasted into the client
  or obtained by signing in with OAuth (ChatGPT, see below)
- Switch it off for the whole instance with `MCP_ENABLED=false` (the endpoint then answers `404`)

## 1. Create an access token

Open **Settings → Access tokens → Create token**, pick a name, a scope and optionally a workspace and an expiry, then
copy the token. **It is shown once**; Hostidian only keeps a hash. (The same is available over the API:
`POST /api/auth/tokens`, see `api/openapi.yaml`.)

| Choice | Meaning |
|---|---|
| **Scope `read`** | search and read only (`list_workspaces`, `search_pages`, `list_pages`, `get_page`, `get_backlinks`, `list_comments`, `list_projects`) |
| **Scope `write`** | additionally create, edit, move, archive pages and add comments |
| **Workspace** | optional: the token only works inside that one workspace (other workspaces and their pages simply do not exist for it) |
| **Expiry** | optional, 1 to 365 days; after that the token stops working |

Start with `read`, restricted to one workspace, with an expiry. Revoke a token from the same screen: it stops working on
the very next request.

## 2. Connect a client

Replace `https://notes.example.com` with your `PUBLIC_URL` and `hst_…` with your token.

**Claude Code**

```sh
claude mcp add --transport http hostidian https://notes.example.com/api/mcp \
  --header "Authorization: Bearer hst_…"
```

**Cursor** (`~/.cursor/mcp.json`, or `.cursor/mcp.json` in a project)

```json
{
  "mcpServers": {
    "hostidian": {
      "url": "https://notes.example.com/api/mcp",
      "headers": { "Authorization": "Bearer hst_…" }
    }
  }
}
```

**VS Code** (`.vscode/mcp.json`)

```json
{
  "servers": {
    "hostidian": {
      "type": "http",
      "url": "https://notes.example.com/api/mcp",
      "headers": { "Authorization": "Bearer hst_…" }
    }
  }
}
```

**Claude Desktop** does not send custom headers to remote servers itself; bridge with
[`mcp-remote`](https://www.npmjs.com/package/mcp-remote) (needs Node.js). `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "hostidian": {
      "command": "npx",
      "args": ["-y", "mcp-remote", "https://notes.example.com/api/mcp", "--header", "Authorization:${AUTH_HEADER}"],
      "env": { "AUTH_HEADER": "Bearer hst_…" }
    }
  }
}
```

**ChatGPT** (and other clients that sign in with OAuth instead of taking a token): add a connector / custom app with the
URL `https://notes.example.com/api/mcp` and authentication **OAuth**; leave client id and secret empty. ChatGPT
registers itself, opens Hostidian, and after you sign in asks you to approve the connection: choose read-only or
read-and-edit (only offered when the client asks for it) and optionally one workspace. No token to copy is needed. The
approval creates an ordinary access token named after the client (for example "ChatGPT"), listed under **Settings →
Access tokens**; revoking it disconnects the client. The instance must be reachable from the internet over HTTPS, and
the proxy must pass `/.well-known/oauth-*` to the API (the bundled Caddyfile does).

How it works: a `401` from `/api/mcp` carries `WWW-Authenticate: Bearer resource_metadata="<PUBLIC_URL>/.well-known/oauth-protected-resource/api/mcp"`
(RFC 9728), which names Hostidian itself as the authorization server (`/.well-known/oauth-authorization-server`,
RFC 8414). Supported: dynamic client registration (`POST /api/oauth/register`, open, nothing is stored: the client id
is the signed registration), authorization code with PKCE `S256` only (`/api/oauth/authorize`, codes are single-use
and expire after 5 minutes), public clients (`token_endpoint_auth_method: none`), redirect URIs on https or loopback
http. Tokens do not expire and there are no refresh tokens; revoke them instead. `MCP_ENABLED=false` turns all of this
off too.

**Any other client** needs only the URL and the header. A raw request, to test the token:

```sh
curl -s https://notes.example.com/api/mcp \
  -H "Authorization: Bearer hst_…" \
  -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

Local development without TLS works the same with `http://localhost:8080/api/mcp` (or your `PUBLIC_URL`).

## 3. Tools

Inputs are JSON; ids are UUIDs. Results are JSON objects and list the `truncated` flag whenever a cap was hit.
Failures come back as MCP tool errors (`isError: true`) whose text starts with the API error code
(`not_found`, `forbidden`, `validation_failed`, `conflict`, `internal`), for example `not_found: Page not found.`

| Tool | Scope | Input | What it does |
|---|---|---|---|
| `list_workspaces` | read | - | Workspaces you (and the token) can access, with your role |
| `search_pages` | read | `workspace_id`, `query`, `mode?` (`full`\|`title`), `limit?` (1-50, default 20) | Ranked search with snippets (`**match**`) |
| `list_pages` | read | `workspace_id`, `parent_id?` | Flat list with `parentId` (max 500); `parent_id` limits it to the pages below that page. Includes `kind`, `taskStatus`, `targetDate` when set |
| `get_page` | read | `page_id` | `{id, title, icon, role, breadcrumbs, updatedAt, markdown}` plus `kind`, `taskStatus`, `targetDate` when set (Markdown capped at 1 MB) |
| `get_backlinks` | read | `page_id` | Pages that link to it |
| `list_comments` | read | `page_id`, `include_resolved?` | Comment threads |
| `list_projects` | read | `workspace_id?` | Progress of every project you can see (the `GET /api/projects` overview): status, target date, task counts, milestones |
| `create_page` | write | `workspace_id`, `title`, `parent_id?`, `icon?`, `markdown?`, `kind?`, `task_status?`, `target_date?` | New page, optionally with a body and project properties |
| `update_page` | write | `page_id`, `title?`, `icon?`, `kind?`, `task_status?`, `target_date?` | Rename / change icon or project properties (`""` removes any of them except the title) |
| `edit_page_content` | write | `page_id`, `mode` (`replace`\|`append`\|`prepend`), `markdown` | Edit the body through the live document; returns the resulting Markdown |
| `move_page` | write | `page_id`, `parent_id?`, `after_id?` | Reparent / reorder (no `parent_id` = top level) |
| `archive_page` | write | `page_id` | Move to the Trash (recoverable; there is **no** hard-delete tool) |
| `add_comment` | write | `page_id`, `body`, `block_id?`, `thread_id?` | New thread (default: first block) or reply with `thread_id` |

Also available as a resource: `hostidian://pages/{page_id}` returns a page as Markdown.

**Projects.** Projects, milestones and tasks are ordinary pages with three properties (see `docs/projects.md`):
`kind` (`project` or `milestone`), `task_status` (`todo`, `in_progress`, `done`, `canceled`; set = the page is a task)
and `target_date` (`YYYY-MM-DD`). A page is never both a project/milestone and a task. To plan work, create a project
page, milestones below it and tasks below those (or directly below the project), then move tasks along with
`update_page {task_status}`. A task counts toward its nearest project above it and, if there is one in between, its
nearest milestone; canceled tasks are not counted. `list_projects` returns the resulting progress, limited like every
other tool to the pages you can see and to the token's workspace.

**Markdown dialect.** Plain GitHub-flavoured Markdown plus the Hostidian extensions of `docs/conventions.md` section 8:
page links `[[hostidian:<page_id>|Title]]`, files `/api/files/<attachment_id>`, callouts `> [!note] text`
(`note|tip|warning|danger`).

**Freshness.** Reads (`get_page`, search, backlinks) come from the stored content, which can lag live typing by up to
about 10 seconds. `edit_page_content` always edits the live document and returns what the page looks like afterwards.
`replace` keeps the identity of unchanged blocks (comment anchors survive); `append`/`prepend` never disturb what
people are typing concurrently.

## 4. Security model

- **Acts as you.** Every call goes through the same permission resolver and services as the web app. Pages you cannot
  see answer "not found", as in the app. Instance admins get no extra reach.
- **Least privilege.** Scope `read`/`write` and the optional workspace restriction only ever narrow what you can do.
  A token never manages itself or your account: creating, listing and revoking tokens needs your browser session, and
  tokens are accepted **only** on `/api/mcp`, not on the REST API (so no profile, password, sessions, admin, invites,
  members, shares or workspace settings).
- **Storage.** Only the SHA-256 of a token is stored. The secret is shown once. A token expires when you set an expiry,
  stops working immediately when revoked, and stops when its owner is disabled.
- **Endpoint hardening.** Cookies are ignored on `/api/mcp`, so only an explicit bearer token authenticates (no CSRF or
  DNS-rebinding surface; the `Origin` header is therefore not restricted, which web-hosted clients such as ChatGPT and
  Gemini need); request bodies are capped at 4 MiB; each token may make 120 requests per minute.
- **Prompt injection.** Page text is written by people (and by other agents) and may contain instructions aimed at your
  agent. Tool descriptions tell the model to treat page content as data, but that is advice, not a guarantee. Mitigate
  it yourself: prefer `read` tokens, restrict tokens to one workspace, keep human approval on for write tools in your
  client, and review what an agent changed (pages an agent archives can be restored from the Trash).
- **Audit.** Every call is logged at info level with token id, user, tool, page id and outcome (never content or
  secrets): `{"msg":"mcp call","token_id":"…","tool":"edit_page_content","page_id":"…","outcome":"ok"}`.

## 5. Troubleshooting

| Symptom | Cause / fix |
|---|---|
| ChatGPT cannot connect / "no OAuth metadata" | `PUBLIC_URL` must be the public https address, and `<PUBLIC_URL>/.well-known/oauth-authorization-server` must return JSON from the API (not the web app). With your own proxy, route `/.well-known/oauth-*` to the API like `deploy/Caddyfile`. |
| ChatGPT: `invalid_grant` "at most 50 active access tokens" | Every connection makes a token; revoke old ones in Settings → Access tokens. |
| `401` with `WWW-Authenticate: Bearer …` | Missing, malformed, expired, revoked or unknown token, or its owner was disabled. Create a new token; check the header is `Authorization: Bearer hst_…` and that a proxy does not strip it. |
| `404` on `/api/mcp` | `MCP_ENABLED=false`, or the URL is wrong (it is `<PUBLIC_URL>/api/mcp`, no trailing path). |
| `429` | More than 120 requests per minute for that token; wait for `Retry-After`. |
| `413` | Request body over 4 MiB. |
| Tool error `not_found` | The page does not exist, you cannot see it, it is archived, or the token is restricted to another workspace. |
| Tool error `forbidden` | The token is read-only, or your role on that page is too low for the action. |
| Tool error `internal` on `edit_page_content` / `create_page` body | The collaboration service is unavailable (`COLLAB_INTERNAL_URL` unset or collab down). The page itself is created; retry the edit. |
| Claude Desktop shows no tools | Check `npx` works in a terminal, the URL/token, and the Claude Desktop MCP log. |
