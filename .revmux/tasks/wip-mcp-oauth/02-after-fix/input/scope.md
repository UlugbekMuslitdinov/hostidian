# Scope: round 2, fixes to round 1 findings (all uncommitted on main)

Focus, the fixes:
- `handlers_oauth.go` `oauthAuthorize`: GET param errors (clientErr) render consent error page 400, no redirect (RFC 9700 §4.11.2); consent POST still redirects
- `handlers_oauth.go`: `randomToken()` + `crypto/rand` removed; codes via `tokens.New()`
- `oauth_test.go` TestOAuthConnectFlow: non-matching redirect_uri (`/cb/x`, `?a=1`, other host) and missing response_type -> 400, no Location
- `mcp_test.go` TestMCPDisabledAnswers404: /.well-known/oauth-*, /api/oauth/authorize -> 404 when MCP_ENABLED=false
- `handlers_mcp.go` mountPublicRoutes comment, `server.go:148` comment
- `docs/deployment.md` (~8, ~188), `docs/architecture.md`, `docker-compose.dev.yml`: /.well-known/oauth-* -> api:8080
- `docs/conventions.md` §2 CSRF exemption, §13 WWW-Authenticate, token-creation, new "OAuth sign-in for MCP clients" block

See it:
```sh
git diff
```
- read untracked: `backend/internal/httpapi/handlers_oauth.go`, `backend/internal/httpapi/oauth_test.go`
- also untracked: `backend/internal/db/sqlcgen/oauth.sql.go`, `backend/migrations/00005_oauth_codes.sql`, `backend/queries/oauth.sql`

Ignore:
- `.revmux/`
- `backend/internal/db/sqlcgen/` generated code, unless inconsistent with queries/migration
