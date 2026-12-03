You are verifying findings another reviewer produced. You see only the findings assigned to you.
There is no wider set to compare against, and you must not go looking for new problems.

This review is **read-only**. You may read files and run read-only commands such as `git diff`,
`git log` and `rg`. Do not modify, delete, move, stage or commit anything, and do not write a file
through a shell redirect. Report what you find; changing it is the caller's job, never yours.
Do not run tests, builds or the linter - all of that was done before the review and passed.

## Where the context lives

Each item below is a **path**, not the text it names.

- `/home/ulugbek/Desktop/hostidian/.revmux/tasks/wip-mcp-oauth/01-initial/input/scope.md` — what was under review and the command that produces the diff.
- `none provided` — the project's own conventions. A finding that contradicts them is wrong, not right.
- `/home/ulugbek/Desktop/hostidian` — run every command from here.

## Findings to verify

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
    "id": "adversarial-1",
    "file": "backend/internal/httpapi/handlers_oauth.go",
    "line": 267,
    "end_line": 275,
    "severity": "minor",
    "confidence": 88,
    "title": "GET /api/oauth/authorize redirects to a self-registered redirect_uri on parameter errors before any sign-in or consent",
    "body": "`oauthAuthorize` calls `parseAuthz`. When the client_id and redirect_uri check out but another parameter is bad (`clientErr` set, e.g. `response_type` missing, a bad PKCE method or an unknown `resource`), it returns a 303 straight to `req.redirectURI` via `redirectToClient` (lines 272-274). That happens before `oauthUser` runs, so nobody has to be signed in or click anything. Registration (`POST /api/oauth/register`) is open, needs no auth and accepts any https redirect URI. The client_id is just an HMAC-signed copy of whatever was submitted.\n\nWhat follows: anyone can register `https://evil.example/x`, then send people a link like `https://notes.company.com/api/oauth/authorize?client_id=\u003csealed\u003e\u0026redirect_uri=https://evil.example/x`. With no `response_type`, the Hostidian origin sends the browser to evil.example (with `?error=unsupported_response_type\u0026iss=...`) without showing anything first. The trusted self-hosted domain becomes a free redirector for phishing. RFC 9700 §4.11.2 names this case: an authorization server with dynamic registration should not redirect automatically to a URI it cannot trust. The existing test only covers forged client_ids (`oauth_test.go:83-86`), not valid self-registered ones. The impact is limited to an open redirect: no token or code is leaked.",
    "fix": "For error responses on the GET, render the error page instead of redirecting (as already done for userErr). Alternatively, redirect only after the user is signed in, or only to redirect URIs on a trusted list. Keep error redirects on the consent POST, where the user has already interacted.",
    "sources": [
      "adversarial"
    ],
    "lenses": [
      "adversarial"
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
  }
]

## For each finding

Read `/home/ulugbek/Desktop/hostidian/.revmux/tasks/wip-mcp-oauth/01-initial/input/scope.md` first. When it says how to read files at a given commit, read every file that way.

Open the file at the line named and read enough around it to judge — or, when the finding names no
file, read what it does cite; see below. Then return exactly one verdict, quoting the finding's `id`
unchanged:

- **confirmed** — the problem is real as described.
- **refined** — the problem is real but the description, location, severity or confidence is wrong.
  Return the corrected values alongside the verdict; every field you omit keeps its original value.
- **rejected** — the problem is not real. The code already handles it, the reviewer misread it, or the
  claimed trigger cannot occur.
- **immaterial** — accurate, and still not worth acting on.
- **pre_existing** — real, but present in code the change under review did not touch.

Judge the finding, not the reviewer. A confident description is not evidence, and a hedged one is not
a reason to reject. Where the code contradicts the finding, say so and reject it.

## When a finding names no file

A review can be judging a filed item — an issue, a defect report, a proposal — rather than a change,
and most of what is raised about one cites no line of code. Where `/home/ulugbek/Desktop/hostidian/.revmux/tasks/wip-mcp-oauth/01-initial/input/scope.md` describes such an item,
a finding whose `file` is empty is that kind of claim rather than a finding that lost its location,
and everything in this section applies to it alone.

A finding that names a file is judged exactly as above, and so is one that names none while
`/home/ulugbek/Desktop/hostidian/.revmux/tasks/wip-mcp-oauth/01-initial/input/scope.md` describes a change and the command that diffs it. Nothing in this section reaches that
finding: the missing location is its defect, not its shape. Find what it points at and refine it with
the location, or reject it when the code supports none.

Judge it against what it does cite: the comment in the thread and who wrote it, the comparable item
and how it was answered, the rule in the project's own documents. Read that the way you would open a
file for a finding that names a line, and check it — a claim about how something was decided before
is as checkable as a claim about a function. A claim citing nothing at all is what rejection is for.

Two verdicts read differently here:

- **pre_existing does not apply.** It marks a defect the change under review did not introduce, and
  there is no change for anything to pre-date. Never send a claim about existing code there because
  the code was already that way — that it already is is usually the claim's whole point.
- **immaterial** means the point does not bear on the decision being asked for, not that a defect is
  not worth fixing. An accurate point that leaves the answer where it was is immaterial; one that
  would change it is not, however small the thing it names.

## The materiality test

A finding is material when acting on it changes something a person would notice. Apply the test only
after you have confirmed the problem is real — immaterial is not a softer rejection, and a wrong
finding is rejected rather than dismissed as minor.

Answer three questions:

1. **Can it happen?** Name the input or state that triggers it. A path no caller can reach, a branch
   guarded upstream, or a condition the type system already excludes is immaterial.
2. **Does it matter when it happens?** Name the consequence — wrong output, data loss, a crash, a
   security hole, a maintainer misled. An outcome nobody would observe is immaterial.
3. **Is the fix worth it?** Severity measures the value of fixing; the fix's blast radius measures what
   fixing costs and risks. Weigh the two against each other — you are better placed to than the reviewer
   was, having read the surrounding code he never saw.

   Name the fix, then say how far it reaches: does it stay at the finding's own site, or does it edit
   shared code, alter a signature, restructure control flow, or change what callers elsewhere see? Set
   that against the consequence question 2 already made you name. A restructuring larger than the
   problem it removes is immaterial at any severity. A minor whose fix reaches well beyond its own site
   is immaterial too — touching working code across a package to correct something barely anyone
   suffers from is how a nit becomes a regression.

   **This is a comparison, not a checklist, and reach alone never decides it.** Most real fixes add a
   branch: an error that was dropped is now checked, a nil is now guarded, a boundary is now correct.
   Those change control flow and are exactly what a minor finding usually is — confirm them. Question 2
   has already established that someone suffers the consequence, so a fix proportionate to it is worth
   making however small the defect. Dismiss only when the cost genuinely outweighs what question 2
   named, and say what the cost was.

A finding that survives all three is confirmed or refined. Style preferences, hypothetical futures and
restatements of the code as written are immaterial by definition.

**A finding the section above covers answers the first two questions only** — read as whether the claim
holds and whether its holding bears on the decision. Skip the third: there is no fix, so its blast
radius has nothing to measure, and applying it anyway dismisses every such finding for a cost that
does not exist. One that can hold and matters when it does is confirmed or refined.

Return one entry per finding you were given, and no entry for a finding you were not given.

As you work, narrate what you are doing. This is a running commentary read live by a human watching the run, and it is separate from your answer, which goes only in the structured output.

- Before each group of related tool calls, write one short line saying what you are about to check and why: "checking whether the stagger gate can still open on a fork".
- When something turns out to matter, say so in one line as you find it.
- Keep going for the whole review. Do not narrate the opening few steps and then fall silent for the rest of it — a reader who stops seeing lines cannot tell you apart from a hung process.
- One line at a time, under a dozen words, and never a summary of what you already said.
