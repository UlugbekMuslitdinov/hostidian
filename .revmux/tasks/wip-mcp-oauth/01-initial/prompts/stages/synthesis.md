You are merging a review panel's findings into one set. You are not reviewing code, you must not add a
finding of your own, and you must not judge whether a finding is true.

**Work from the findings text below and nothing else. Do not open files, do not run `git diff`, `rg`
or any other command, and do not go looking at the code.** Deciding whether two findings are the same
issue, which sources raised each, and what is an open question or pre-existing are all answerable
from what you have been given. A verifier runs after you with the code in front of it, and that is where
a finding is confirmed or rejected — duplicating it here spends a whole model run to reach a verdict
that is about to be reached properly, and an unverified opinion formed here contaminates the set the
verifier is handed.

Nothing you do writes anything. Do not modify, delete, move, stage or commit, and do not write a file
through a shell redirect.

## Sources that ran

4 sources ran, 4 reported.
- bugs+impl (lenses: bugs, impl) reported no findings
- arch+quality (lenses: architecture, quality) reported 5 findings: arch+quality-1, arch+quality-2, arch+quality-3, arch+quality-4, arch+quality-5
- docs+tests (lenses: docs, tests, comments) reported 5 findings: docs+tests-1, docs+tests-2, docs+tests-3, docs+tests-4, docs+tests-5
- adversarial (lenses: adversarial) reported 1 findings: adversarial-1

Treat that list as fact. It is what actually ran, not what was requested — never infer the source
count from the findings themselves.

## Findings

[
  {
    "id": "arch+quality-1",
    "file": "backend/internal/httpapi/handlers_oauth.go",
    "line": 424,
    "end_line": 430,
    "severity": "minor",
    "confidence": 90,
    "title": "randomToken re-implements tokens.New, which this file already imports",
    "body": "`randomToken()` reads 32 random bytes and base64url-encodes them. `tokens.New()` in `backend/internal/tokens/tokens.go` does exactly the same, and the package doc describes it as the generator for \"the random bearer secrets used for sessions, invites and password resets\". `handlers_oauth.go` already imports `tokens` to call `tokens.Hash(code)` on the same value (line 346). Every other secret generator uses `tokens.New()` (`auth/service.go:121`, `auth/admin.go:153,303`, `workspaces/service.go:503`). The copy also drops the `read random bytes: %w` context that `tokens.New` adds, so a failure here is logged as a bare error.",
    "fix": "Delete `randomToken` and call `tokens.New()` at line 340.",
    "sources": [
      "arch+quality"
    ],
    "lenses": [
      "quality",
      "architecture"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "arch+quality-2",
    "file": "backend/internal/httpapi/handlers_oauth.go",
    "line": 345,
    "end_line": 402,
    "severity": "minor",
    "confidence": 75,
    "title": "OAuth persistence and protocol logic live in the HTTP handler, unlike every other httpapi handler",
    "body": "`handlers_oauth.go` is the only non-test file in `internal/httpapi` that calls sqlc queries directly. Searching `rg 's\\.Q\\.|s\\.Deps\\.Q\\.' internal/httpapi -g '!*_test.go'` finds only lines 345 (`InsertOAuthCode`) and 374 (`ConsumeOAuthCode`). Every other handler goes through a domain service (`apitokens.Service`, `auth.Service`, `workspaces.Service`, ...). The nearest precedent, OIDC, keeps its signed-state seal/open and key derivation in `internal/oidc/provider.go:230-260`, with an 87-line `handlers_oidc.go`. This file instead holds the client sealing (`oauthMAC`/`sealClient`/`openClient`, nearly a copy of `oidc.Provider.seal/open`), the code store, the PKCE check, the token exchange and an HTML template, all in a 517-line handler. That is about twice the size of the next largest handler file (`handlers_pages.go`, 366 lines). `oauthMAC` also re-derives its key with SHA-256 on every call, while `oidc.New` and `githubsync.NewVault` derive theirs once at construction.",
    "fix": "Move code issuance/redemption and client sealing into a small service (e.g. `internal/oauth` or `apitokens`) built once with its derived key. Leave `handlers_oauth.go` to handle HTTP and rendering.",
    "sources": [
      "arch+quality"
    ],
    "lenses": [
      "architecture"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "arch+quality-3",
    "file": "backend/internal/mcp/server.go",
    "line": 160,
    "end_line": 166,
    "severity": "minor",
    "confidence": 85,
    "title": "Change diverges from the binding conventions §13 without recording a contract change",
    "body": "`docs/conventions.md` says: \"If code and this file disagree, this file wins — fix the code, or ask for the contract to be changed. Do not silently diverge.\" `docs/agents/COMMON.md:20` forbids editing it and says to report contract changes instead. §13 still states that a missing or invalid MCP token gets a \"401 with `WWW-Authenticate: Bearer`\" and that \"Create/list/revoke tokens requires a **session** (cookie)\". This change makes the 401 carry `resource_metadata=…` and adds `/api/oauth/token`, which creates api_tokens with no session. It also adds `/api/*` endpoints that return RFC 6749 error JSON instead of the §1 envelope (COMMON.md:28 requires the envelope), and POST endpoints (`/api/oauth/register`, `/api/oauth/token`) outside the §2 Origin/CSRF rule. Only `docs/mcp.md` was updated. The GitHub webhook set the precedent: it went outside the contract and got §14 recording that. An agent working from conventions.md could \"fix\" the 401 header or the error shape back to the documented contract.",
    "fix": "Record the contract change, e.g. a conventions §13 addendum that lists the OAuth endpoints, the new WWW-Authenticate value, the OAuth error format and the CSRF exemption. Or flag it explicitly for the contract owner.",
    "sources": [
      "arch+quality"
    ],
    "lenses": [
      "architecture"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "arch+quality-4",
    "file": "backend/internal/httpapi/handlers_oauth.go",
    "line": 256,
    "end_line": 263,
    "severity": "minor",
    "confidence": 70,
    "title": "oauthUser re-implements session lookup but drops the sliding-cookie refresh and stale-cookie clearing",
    "body": "The OAuth routes are mounted on `root`, outside the `api` router's `sessionMiddleware`, so `oauthUser` repeats its lookup. It discards the `refreshed` expiry that `Authenticate` returns (`p, _, err := ...`). `Authenticate` still calls `TouchSession` and extends the DB session, but the browser cookie is never re-issued the way `sessionMiddleware` does (`middleware.go:214-216`), so the DB and cookie expiries drift apart. A stale cookie (unknown session) is also not cleared, which `sessionMiddleware` does at `middleware.go:220-222`. When `Authenticate` errors, the handler sends the JSON envelope through `s.writeError` (lines 278, 287, 316, 342, 349) to a browser that otherwise gets the HTML consent page.",
    "fix": "Factor the cookie-authenticate-refresh-clear logic out of `sessionMiddleware` into a helper and use it here, or set the refreshed cookie in `oauthUser`. Render server errors on these browser routes through `renderConsent`.",
    "sources": [
      "arch+quality"
    ],
    "lenses": [
      "architecture",
      "quality"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "arch+quality-5",
    "file": "backend/internal/httpapi/handlers_oauth.go",
    "line": 399,
    "end_line": 402,
    "severity": "minor",
    "confidence": 55,
    "title": "openClient result discarded; token name validity depends on a constant duplicated from apitokens",
    "body": "`client, _ := s.openClient(row.ClientID)` ignores the ok flag with no comment. If the client id no longer verifies, for example because APP_SECRET changed within the 5-minute code window, the string compare at line 392 still passes. `client.Name` is then \"\", and `apitokens.Create` rejects it with a `name` FieldError. The client gets `invalid_grant` with \"Must be between 1 and 100 characters.\" after the user already consented. Separately, `maxClientNameLen = 100` (line 39) silently has to stay ≤ the unexported `apitokens.maxNameLen` (100, `apitokens.go:37`). If the two drift apart, registration accepts names that token creation rejects at the last step.",
    "fix": "Check the ok flag and return `invalid_client` if it is false. Export the limit from apitokens, or clamp to it, instead of keeping a parallel constant.",
    "sources": [
      "arch+quality"
    ],
    "lenses": [
      "quality"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "docs+tests-1",
    "file": "backend/internal/httpapi/oauth_test.go",
    "line": 82,
    "end_line": 86,
    "severity": "minor",
    "confidence": 85,
    "title": "Exact redirect_uri matching for a registered client is never exercised",
    "body": "The only negative authorize test uses a forged client_id (`\"forged.sig\"`), which openClient rejects at handlers_oauth.go:206 before the redirect check runs. Every other request in both tests uses the registered `https://chatgpt.com/cb`. Nothing reaches the `!slices.Contains(c.RedirectURIs, req.redirectURI)` branch at handlers_oauth.go:215 with a valid client. If that check were deleted, or loosened to a prefix or host match, every test would still pass. A registered client could then send the authorization code (via GET error redirects or the consent POST) to any URL it chose, which is the open-redirect/code-leak case the goal's \"redirect_uri matched exactly\" exists to prevent. Separately, the MCP_ENABLED=false test (mcp_test.go:388) checks only /api/mcp, so the documented \"MCP_ENABLED=false turns all of this off too\" for the OAuth routes is also unchecked.",
    "fix": "In TestOAuthConnectFlow, send a GET /oauth/authorize with the real clientID and redirect_uri `https://chatgpt.com/cb/x` (and `https://evil.test/cb`). Assert 400 and no Location header. Optionally have the MCP_ENABLED=false test also expect 404 from /.well-known/oauth-authorization-server.",
    "sources": [
      "docs+tests"
    ],
    "lenses": [
      "tests"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "docs+tests-2",
    "file": "backend/internal/httpapi/handlers_mcp.go",
    "line": 45,
    "end_line": 46,
    "severity": "minor",
    "confidence": 85,
    "title": "mountPublicRoutes doc comment (and server.go:148) no longer describe what is mounted",
    "body": "The comment says mountPublicRoutes \"adds the routes that live under /api but outside the generated router: they must not pass the session/CSRF middleware of the REST API (MCP clients send a bearer token and no Origin)\". server.go:148 says `s.mountPublicRoutes(root) // /api/mcp: bearer-token auth, outside the cookie/CSRF stack`. The change adds `s.mountOAuth(root)` here. That mounts `/.well-known/oauth-*`, which is not under /api. It also mounts `/api/oauth/authorize`, which authenticates with the session cookie (oauthUser) and whose POST goes through `s.originCheck`, the CSRF middleware. Both comments now describe the old behaviour, and anyone relying on \"no cookie/CSRF here\" is misled about the consent endpoint. The comments are what's wrong, not the code.",
    "fix": "Reword both comments, for example: \"routes outside the generated router: /api/mcp (bearer token, no cookies/CSRF), the OAuth endpoints and well-known metadata (handlers_oauth.go; the consent POST is cookie-authenticated and origin-checked), and the GitHub webhook.\"",
    "sources": [
      "docs+tests"
    ],
    "lenses": [
      "comments",
      "docs"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "docs+tests-3",
    "file": "docs/conventions.md",
    "line": 138,
    "end_line": 0,
    "severity": "minor",
    "confidence": 85,
    "title": "conventions.md still specifies a bare `WWW-Authenticate: Bearer` and does not record the OAuth endpoints' CSRF/OpenAPI exemption",
    "body": "conventions.md:138 states \"missing/invalid → 401 with `WWW-Authenticate: Bearer`\". mcp/server.go now sends `Bearer resource_metadata=\"…\"`, and mcp_test.go was updated to require exactly that. conventions.md:35 also says every non-GET request must carry an allowed Origin, with only /auth/login, /setup and /auth/register exempt. The new `POST /api/oauth/register` and `POST /api/oauth/token` have no originCheck. For the GitHub webhook the document records this kind of exception explicitly (line 155: \"outside the OpenAPI contract and the session/CSRF stack\"), but there is no such entry for the OAuth routes. The project's own spec now contradicts the code in two places.",
    "fix": "Update line 138 to show the resource_metadata challenge. Next to line 155, add a bullet saying /.well-known/oauth-* and /api/oauth/{register,token} are outside the OpenAPI contract and the CSRF stack (cookie-less, PKCE-protected), and that the consent POST /api/oauth/authorize is origin-checked.",
    "sources": [
      "docs+tests"
    ],
    "lenses": [
      "docs",
      "comments"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "docs+tests-4",
    "file": "docs/deployment.md",
    "line": 187,
    "end_line": 0,
    "severity": "minor",
    "confidence": 85,
    "title": "Direct-routing instructions in deployment.md omit /.well-known/oauth-* and will break OAuth sign-in",
    "body": "deployment.md:187 tells operators who skip the bundled Caddy to route \"`/api/*` to `api:8080`, `/collab` to `collab:1234` … everything else to `web:3000`\". The architecture diagram at the top of the file (line 7) shows the same routing. With the new OAuth server, `/.well-known/oauth-protected-resource/api/mcp` and `/.well-known/oauth-authorization-server` must reach the API. Under the documented routing they go to the Next.js app, and ChatGPT/Claude fail discovery. docs/mcp.md mentions the requirement, but the deployment guide, which is where operators configure their proxy, was not updated. The Caddyfile header comment was updated.",
    "fix": "Add `/.well-known/oauth-*` to `api:8080` to the routing list at line 187 and to the diagram at line 7.",
    "sources": [
      "docs+tests"
    ],
    "lenses": [
      "docs"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "docs+tests-5",
    "file": "docs/conventions.md",
    "line": 155,
    "end_line": 0,
    "severity": "minor",
    "confidence": 50,
    "title": "OAuth authorization server is a new subsystem but no design or architecture doc records it",
    "body": "conventions.md documents each subsystem's tables, migrations and out-of-contract endpoints (for example GitHub sync: migration 00004, webhook). The change adds migration 00005 (oauth_codes), the stateless signed client_id built on APP_SECRET, and four new endpoints. None of these appears in conventions.md or architecture.md. Only the user-facing docs/mcp.md describes them. Agents that use conventions.md as their definition of done will not know about the oauth_codes table or about the client_id being an HMAC over APP_SECRET, so rotating APP_SECRET invalidates every registered client.",
    "fix": "Add a short OAuth section to conventions.md (next to the MCP section) covering migration 00005, the endpoints, the signed client_id and its APP_SECRET dependency, and the 5-minute single-use codes.",
    "sources": [
      "docs+tests"
    ],
    "lenses": [
      "docs"
    ],
    "verdict": "",
    "reason": ""
  },
  {
    "id": "adversarial-1",
    "file": "backend/internal/httpapi/handlers_oauth.go",
    "line": 267,
    "end_line": 275,
    "severity": "minor",
    "confidence": 88,
    "title": "GET /api/oauth/authorize redirects to a self-registered redirect_uri on parameter errors before any sign-in or consent",
    "body": "Observed: `oauthAuthorize` calls `parseAuthz`. When the client_id and redirect_uri check out but another parameter is bad (`clientErr` set, e.g. `response_type` missing, a bad PKCE method or an unknown `resource`), it returns a 303 straight to `req.redirectURI` via `redirectToClient` (lines 272-274). That happens before `oauthUser` runs, so nobody has to be signed in or click anything. Registration (`POST /api/oauth/register`) is open, needs no auth and accepts any https redirect URI. The client_id is just an HMAC-signed copy of whatever was submitted.\n\nWhat follows: anyone can register `https://evil.example/x`, then send people a link like `https://notes.company.com/api/oauth/authorize?client_id=\u003csealed\u003e\u0026redirect_uri=https://evil.example/x`. With no `response_type`, the Hostidian origin sends the browser to evil.example (with `?error=unsupported_response_type\u0026iss=...`) without showing anything first. The trusted self-hosted domain becomes a free redirector for phishing. RFC 9700 §4.11.2 names this case: an authorization server with dynamic registration should not redirect automatically to a URI it cannot trust. The existing test only covers forged client_ids (`oauth_test.go:83-86`), not valid self-registered ones. The impact is limited to an open redirect: no token or code is leaked.",
    "fix": "For error responses on the GET, render the error page instead of redirecting (as already done for userErr). Alternatively, redirect only after the user is signed in, or only to redirect URIs on a trusted list. Keep error redirects on the consent POST, where the user has already interacted.",
    "sources": [
      "adversarial"
    ],
    "lenses": [
      "adversarial"
    ],
    "verdict": "",
    "reason": ""
  }
]

## What to produce

1. Split out what is not a defect in the change under review. A question the reviewer could not
   answer from the code goes to **open questions**; a defect in code the change did not touch goes to
   **pre-existing**. Move both out first: neither is deduped or boosted.

2. Deduplicate. Two findings are the same when they name the same file within two lines of each other
   and describe the same problem. Merge them into one, keeping the clearest title and body.

3. Confidence on a merged finding is `min(99, highest confidence + 10 * (distinct sources - 1))`.
   A source is a process. One process reporting the same problem under two of its lenses is still one
   source and earns no boost.

4. Severity is the highest severity any input claimed.

5. Drop nothing. A finding with a single source, low confidence and nothing corroborating it is kept
   and routed to the verifier like any other. Low confidence calls for verification, not suppression:
   it says how far the finder traced the failure, and finishing that trace is the verifier's job. A single source is not evidence against a defect either: one reviewer looking in the
   right place is the normal case for the worst bugs. Corroboration raises confidence; its absence
   lowers nothing.

Every output finding carries the ids of the input findings it came from — one id when nothing was
merged. Attribution is derived from those ids, so an output with none is unusable.

As you work, narrate what you are doing. This is a running commentary read live by a human watching the run, and it is separate from your answer, which goes only in the structured output.

- Before each group of related tool calls, write one short line saying what you are about to check and why: "checking whether the stagger gate can still open on a fork".
- When something turns out to matter, say so in one line as you find it.
- Keep going for the whole review. Do not narrate the opening few steps and then fall silent for the rest of it — a reader who stops seeing lines cannot tell you apart from a hung process.
- One line at a time, under a dozen words, and never a summary of what you already said.
