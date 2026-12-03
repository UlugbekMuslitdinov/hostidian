# Scope: uncommitted OAuth for MCP on `main`

- Unstaged edits (nothing staged) plus 5 untracked new files
- See it:
  ```
  git status --short
  git diff
  ```
- `git diff` omits untracked files: read these 5 in full
  - backend/internal/httpapi/handlers_oauth.go
  - backend/migrations/00005_oauth_codes.sql
  - backend/queries/oauth.sql
  - backend/internal/db/sqlcgen/oauth.sql.go
  - backend/internal/httpapi/oauth_test.go
- Scale: tracked 8 files, +76/-20; untracked 787 lines (handlers_oauth.go 517)

## Read in full / closely
- handlers_oauth.go: discovery, registration, authorize, consent, token
- `git diff` of handlers_mcp.go, mcp/server.go (401 WWW-Authenticate)
- migration 00005_oauth_codes.sql
- `git diff` of web/src/components/auth/login-form.tsx (post-login redirect to /api/)
- deploy/Caddyfile, deploy/Caddyfile.dev (/.well-known/oauth-* routing)
- docs/mcp.md diff: check claims against code
- Tests: oauth_test.go, mcp_test.go diff

## Ignore / special
- sqlcgen/models.go and sqlcgen/oauth.sql.go are sqlc-generated: check consistency with queries/oauth.sql and the migration, not style
- No other exclusions
