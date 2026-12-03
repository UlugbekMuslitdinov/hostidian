# Review: wip-mcp-oauth / 01-initial

scope: `/home/ulugbek/Desktop/hostidian/.revmux/tasks/wip-mcp-oauth/01-initial/input/scope.md`

## Minor

### randomToken re-implements tokens.New, which this file already imports

`backend/internal/httpapi/handlers_oauth.go:424-430`

`randomToken()` reads 32 random bytes and base64url-encodes them. `tokens.New()` in `backend/internal/tokens/tokens.go` does exactly the same, and the package doc describes it as the generator for "the random bearer secrets used for sessions, invites and password resets". `handlers_oauth.go` already imports `tokens` to call `tokens.Hash(code)` on the same value (line 346). Every other secret generator uses `tokens.New()` (`auth/service.go:121`, `auth/admin.go:153,303`, `workspaces/service.go:503`). The copy also drops the `read random bytes: %w` context that `tokens.New` adds, so a failure here is logged as a bare error.

Fix: Delete `randomToken` and call `tokens.New()` at line 340.

Verifier: randomToken (lines 424-430) is byte-for-byte tokens.New minus the error wrap; tokens is already imported; one-line swap at line 340.

_confidence: 90 | sources: arch+quality | lenses: quality, architecture | verdict: confirmed_

### GET /api/oauth/authorize redirects to a self-registered redirect_uri on parameter errors before any sign-in or consent

`backend/internal/httpapi/handlers_oauth.go:267-275`

`oauthAuthorize` calls `parseAuthz`. When the client_id and redirect_uri check out but another parameter is bad (`clientErr` set, e.g. `response_type` missing, a bad PKCE method or an unknown `resource`), it returns a 303 straight to `req.redirectURI` via `redirectToClient` (lines 272-274). That happens before `oauthUser` runs, so nobody has to be signed in or click anything. Registration (`POST /api/oauth/register`) is open, needs no auth and accepts any https redirect URI. The client_id is just an HMAC-signed copy of whatever was submitted.

What follows: anyone can register `https://evil.example/x`, then send people a link like `https://notes.company.com/api/oauth/authorize?client_id=<sealed>&redirect_uri=https://evil.example/x`. With no `response_type`, the Hostidian origin sends the browser to evil.example (with `?error=unsupported_response_type&iss=...`) without showing anything first. The trusted self-hosted domain becomes a free redirector for phishing. RFC 9700 §4.11.2 names this case: an authorization server with dynamic registration should not redirect automatically to a URI it cannot trust. The existing test only covers forged client_ids (`oauth_test.go:83-86`), not valid self-registered ones. The impact is limited to an open redirect: no token or code is leaked.

Fix: For error responses on the GET, render the error page instead of redirecting (as already done for userErr). Alternatively, redirect only after the user is signed in, or only to redirect URIs on a trusted list. Keep error redirects on the consent POST, where the user has already interacted.

Verifier: parseAuthz returns clientErr after client/redirect checks pass, and oauthAuthorize redirects at 272-274 before oauthUser; registration is open with any https URI, so it is an unauthenticated open redirect via the trusted origin (RFC 9700 §4.11.2); local fix.

_confidence: 88 | sources: adversarial | lenses: adversarial | verdict: confirmed_

### Exact redirect_uri matching for a registered client is never exercised

`backend/internal/httpapi/oauth_test.go:82-86`

The only negative authorize test uses a forged client_id (`"forged.sig"`), which openClient rejects at handlers_oauth.go:206 before the redirect check runs. Every other request in both tests uses the registered `https://chatgpt.com/cb`. Nothing reaches the `!slices.Contains(c.RedirectURIs, req.redirectURI)` branch at handlers_oauth.go:215 with a valid client. If that check were deleted, or loosened to a prefix or host match, every test would still pass. A registered client could then send the authorization code (via GET error redirects or the consent POST) to any URL it chose, which is the open-redirect/code-leak case the goal's "redirect_uri matched exactly" exists to prevent. Separately, the MCP_ENABLED=false test (mcp_test.go:388) checks only /api/mcp, so the documented "MCP_ENABLED=false turns all of this off too" for the OAuth routes is also unchecked.

Fix: In TestOAuthConnectFlow, send a GET /oauth/authorize with the real clientID and redirect_uri `https://chatgpt.com/cb/x` (and `https://evil.test/cb`). Assert 400 and no Location header. Optionally have the MCP_ENABLED=false test also expect 404 from /.well-known/oauth-authorization-server.

Verifier: Only negative authorize test (oauth_test.go:83) uses forged.sig, rejected at openClient; no test reaches the slices.Contains redirect check with a valid client, and mcp_test.go:388 checks only /api/mcp.

_confidence: 85 | sources: docs+tests | lenses: tests | verdict: confirmed_

### mountPublicRoutes doc comment (and server.go:148) no longer describe what is mounted

`backend/internal/httpapi/handlers_mcp.go:45-46`

The mountPublicRoutes doc comment (handlers_mcp.go:45-46) says these routes "live under /api but outside the generated router: they must not pass the session/CSRF middleware". The change adds `s.mountOAuth(root)` here. That mounts `/.well-known/oauth-*`, which is not under /api. It also mounts `POST /api/oauth/authorize`, which authenticates with the session cookie (oauthUser) and runs through `s.originCheck`. The comment now misdescribes what is mounted. The server.go:148 line comment ("/api/mcp: bearer-token auth...") was already too narrow before this change because the GitHub webhook was mounted there too. Updating it at the same time is still worthwhile.

Fix: Reword the mountPublicRoutes comment (and optionally server.go:148), e.g. "routes outside the generated router: /api/mcp (bearer token, no cookies/CSRF), the OAuth endpoints and /.well-known metadata (handlers_oauth.go; the consent POST is cookie-authenticated and origin-checked), and the GitHub webhook."

Verifier: The handlers_mcp.go comment says routes live under /api and avoid session/CSRF, but the change adds /.well-known/* and a cookie-auth, originCheck'd consent POST; the server.go:148 comment was already incomplete (it omits the GitHub webhook), so only the handlers_mcp.go comment is newly made wrong.

_confidence: 85 | sources: docs+tests | lenses: comments, docs | verdict: refined_

### conventions.md still specifies a bare `WWW-Authenticate: Bearer` and does not record the OAuth endpoints' CSRF/OpenAPI exemption

`docs/conventions.md:138`

conventions.md:138 states "missing/invalid → 401 with `WWW-Authenticate: Bearer`". mcp/server.go now sends `Bearer resource_metadata="…"`, and mcp_test.go was updated to require exactly that. conventions.md:35 also says every non-GET request must carry an allowed Origin, with only /auth/login, /setup and /auth/register exempt. The new `POST /api/oauth/register` and `POST /api/oauth/token` have no originCheck. For the GitHub webhook the document records this kind of exception explicitly (line 155: "outside the OpenAPI contract and the session/CSRF stack"), but there is no such entry for the OAuth routes. The project's own spec now contradicts the code in two places.

Fix: Update line 138 to show the resource_metadata challenge. Next to line 155, add a bullet saying /.well-known/oauth-* and /api/oauth/{register,token} are outside the OpenAPI contract and the CSRF stack (cookie-less, PKCE-protected), and that the consent POST /api/oauth/authorize is origin-checked.

Verifier: conventions.md:138 still shows a bare `WWW-Authenticate: Bearer` while server.go now adds resource_metadata. Line 35 exempts only login/setup/register from the Origin check, yet handlers_oauth.go:51,54 mount POST /api/oauth/register and /token without originCheck. Line 155 records the webhook exemption but nothing records these routes.

_confidence: 85 | sources: docs+tests | lenses: docs, comments | verdict: confirmed_

### Direct-routing instructions in deployment.md omit /.well-known/oauth-* and will break OAuth sign-in

`docs/deployment.md:187`

deployment.md:187 tells operators who skip the bundled Caddy to route "`/api/*` to `api:8080`, `/collab` to `collab:1234` … everything else to `web:3000`". The architecture diagram at the top of the file (line 7) shows the same routing. With the new OAuth server, `/.well-known/oauth-protected-resource/api/mcp` and `/.well-known/oauth-authorization-server` must reach the API. Under the documented routing they go to the Next.js app, and ChatGPT/Claude fail discovery. docs/mcp.md mentions the requirement, but the deployment guide, which is where operators configure their proxy, was not updated. The Caddyfile header comment was updated.

Fix: Add `/.well-known/oauth-*` to `api:8080` to the routing list at line 187 and to the diagram at line 7.

Verifier: The deployment.md:7 diagram and the :187 direct-routing text send everything outside /api, /collab and /internal to web:3000, so /.well-known/oauth-* (needed for discovery) would hit Next.js. Only the Caddyfiles and mcp.md were updated.

_confidence: 85 | sources: docs+tests | lenses: docs | verdict: confirmed_

### Change diverges from the binding conventions §13 without recording a contract change

`backend/internal/mcp/server.go:160-166`

`docs/conventions.md` says: "If code and this file disagree, this file wins — fix the code, or ask for the contract to be changed. Do not silently diverge." `docs/agents/COMMON.md:20` forbids editing it and says to report contract changes instead. §13 still states that a missing or invalid MCP token gets a "401 with `WWW-Authenticate: Bearer`" and that "Create/list/revoke tokens requires a **session** (cookie)". This change makes the 401 carry `resource_metadata=…` and adds `/api/oauth/token`, which creates api_tokens with no session. It also adds `/api/*` endpoints that return RFC 6749 error JSON instead of the §1 envelope (COMMON.md:28 requires the envelope), and POST endpoints (`/api/oauth/register`, `/api/oauth/token`) outside the §2 Origin/CSRF rule. Only `docs/mcp.md` was updated. The GitHub webhook set the precedent: it went outside the contract and got §14 recording that. An agent working from conventions.md could "fix" the 401 header or the error shape back to the documented contract.

Fix: Record the contract change, e.g. a conventions §13 addendum that lists the OAuth endpoints, the new WWW-Authenticate value, the OAuth error format and the CSRF exemption. Or flag it explicitly for the contract owner.

Verifier: Verified: conventions.md §1/§2/§13 contradict the new 401 header, the OAuth error shape, the code-based token minting and the CSRF exemption for register/token. conventions.md is unchanged, and a docs-only addendum like §14 is a cheap fix.

_confidence: 85 | sources: arch+quality | lenses: architecture | verdict: confirmed_

## Immaterial

### OAuth persistence and protocol logic live in the HTTP handler, unlike every other httpapi handler

`backend/internal/httpapi/handlers_oauth.go:345-402`

`handlers_oauth.go` is the only non-test file in `internal/httpapi` that calls sqlc queries directly. Searching `rg 's\.Q\.|s\.Deps\.Q\.' internal/httpapi -g '!*_test.go'` finds only lines 345 (`InsertOAuthCode`) and 374 (`ConsumeOAuthCode`). Every other handler goes through a domain service (`apitokens.Service`, `auth.Service`, `workspaces.Service`, ...). The nearest precedent, OIDC, keeps its signed-state seal/open and key derivation in `internal/oidc/provider.go:230-260`, with an 87-line `handlers_oidc.go`. This file instead holds the client sealing (`oauthMAC`/`sealClient`/`openClient`, nearly a copy of `oidc.Provider.seal/open`), the code store, the PKCE check, the token exchange and an HTML template, all in a 517-line handler. That is about twice the size of the next largest handler file (`handlers_pages.go`, 366 lines). `oauthMAC` also re-derives its key with SHA-256 on every call, while `oidc.New` and `githubsync.NewVault` derive theirs once at construction.

Fix: Move code issuance/redemption and client sealing into a small service (e.g. `internal/oauth` or `apitokens`) built once with its derived key. Leave `handlers_oauth.go` to handle HTTP and rendering.

Verifier: Accurate (only s.Q calls in httpapi are lines 345/374), but extracting a new service package is a restructuring larger than the layering inconsistency it removes; per-call SHA-256 key derivation is negligible.

_confidence: 75 | sources: arch+quality | lenses: architecture | verdict: immaterial_

### oauthUser re-implements session lookup but drops the sliding-cookie refresh and stale-cookie clearing

`backend/internal/httpapi/handlers_oauth.go:256-263`

The OAuth routes are mounted on `root`, outside the `api` router's `sessionMiddleware`, so `oauthUser` repeats its lookup. It discards the `refreshed` expiry that `Authenticate` returns (`p, _, err := ...`). `Authenticate` still calls `TouchSession` and extends the DB session, but the browser cookie is never re-issued the way `sessionMiddleware` does (`middleware.go:214-216`), so the DB and cookie expiries drift apart. A stale cookie (unknown session) is also not cleared, which `sessionMiddleware` does at `middleware.go:220-222`. When `Authenticate` errors, the handler sends the JSON envelope through `s.writeError` (lines 278, 287, 316, 342, 349) to a browser that otherwise gets the HTML consent page.

Fix: Factor the cookie-authenticate-refresh-clear logic out of `sessionMiddleware` into a helper and use it here, or set the refreshed cookie in `oauthUser`. Render server errors on these browser routes through `renderConsent`.

Verifier: Authenticate only touches every 5 minutes (touchInterval) with a 30-day TTL, so cookie/DB drift is at most minutes and the next REST call re-issues the cookie; a stale cookie on this route just leads to the login redirect, and DB-error JSON responses are rare.

_confidence: 70 | sources: arch+quality | lenses: architecture, quality | verdict: immaterial_

### openClient result discarded; token name validity depends on a constant duplicated from apitokens

`backend/internal/httpapi/handlers_oauth.go:399-402`

`client, _ := s.openClient(row.ClientID)` ignores the ok flag with no comment. If the client id no longer verifies, for example because APP_SECRET changed within the 5-minute code window, the string compare at line 392 still passes. `client.Name` is then "", and `apitokens.Create` rejects it with a `name` FieldError. The client gets `invalid_grant` with "Must be between 1 and 100 characters." after the user already consented. Separately, `maxClientNameLen = 100` (line 39) silently has to stay ≤ the unexported `apitokens.maxNameLen` (100, `apitokens.go:37`). If the two drift apart, registration accepts names that token creation rejects at the last step.

Fix: Check the ok flag and return `invalid_client` if it is false. Export the limit from apitokens, or clamp to it, instead of keeping a parallel constant.

Verifier: Trigger needs APP_SECRET to change within the 5-minute code window, and the outcome is only a confusing invalid_grant message; both name limits are currently 100, so the duplicated constant causes no failure today.

_confidence: 55 | sources: arch+quality | lenses: quality | verdict: immaterial_

### OAuth authorization server is a new subsystem but no design or architecture doc records it

`docs/conventions.md:155`

conventions.md documents each subsystem's tables, migrations and out-of-contract endpoints (for example GitHub sync: migration 00004, webhook). The change adds migration 00005 (oauth_codes), the stateless signed client_id built on APP_SECRET, and four new endpoints. None of these appears in conventions.md or architecture.md. Only the user-facing docs/mcp.md describes them. Agents that use conventions.md as their definition of done will not know about the oauth_codes table or about the client_id being an HMAC over APP_SECRET, so rotating APP_SECRET invalidates every registered client.

Fix: Add a short OAuth section to conventions.md (next to the MCP section) covering migration 00005, the endpoints, the signed client_id and its APP_SECRET dependency, and the 5-minute single-use codes.

Verifier: Accurate, but the endpoint/CSRF documentation is already docs+tests-3's fix. mcp.md documents the codes, PKCE and signed client_id, and the table is visible in migration 00005. APP_SECRET rotation only forces re-registration because issued tokens stay valid, and that would belong in deployment.md:338, not in a new conventions section.

_confidence: 50 | sources: docs+tests | lenses: docs | verdict: immaterial_

## Sources

| agent | executor | model | effort | tokens | raised | status |
| --- | --- | --- | --- | --- | --- | --- |
| bugs+impl | claude | claude-opus-5-5 (requested opus) | high | 871033 | 0 | ok, nothing raised |
| arch+quality | claude | claude-opus-5-5 (requested opus) | high | 648971 | 5 | ok |
| docs+tests | claude | claude-opus-5-5 (requested opus) | high | 529155 | 5 | ok |
| adversarial | claude | claude-opus-5-5 (requested opus) | high | 1190421 | 1 | ok |
