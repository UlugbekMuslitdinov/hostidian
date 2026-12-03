# Review: wip-mcp-oauth / 03-adversarial-claude

scope: `/home/ulugbek/Desktop/hostidian/.revmux/tasks/wip-mcp-oauth/03-adversarial-claude/input/scope.md`

No findings.

## Pre-existing

### §2 CSRF exempt list names three endpoints; csrfExempt in code has four (/auth/password-reset/confirm missing)

`docs/conventions.md:35`

This change edits the §2 CSRF bullet to add a sentence about the OAuth exemption. The bullet still says that requests with no Origin and no session cookie are allowed only for `/auth/login`, `/setup` and `/auth/register`. The `csrfExempt` map in backend/internal/httpapi/middleware.go:135-140 also includes `/auth/password-reset/confirm`. Anyone who treats this conventions doc as the contract would expect a POST to /api/auth/password-reset/confirm with no cookie and no Origin to get a 403, but the server accepts it. The endpoint was missing from the list before this change. It is reported here because the change rewrote this line and left the list wrong. The problem is in documentation only, so the impact is limited.

Fix: Add `/auth/password-reset/confirm` to the list in the §2 CSRF bullet.

Verifier: The doc is wrong: `csrfExempt` in middleware.go:135-140 includes /auth/password-reset/confirm, but §2 of the doc lists only three endpoints. The diff did not cause this. It left that list unchanged and only appended a sentence about the OAuth endpoints to the end of the same line, so the omission was already there.

_confidence: 90 | sources: lenses | lenses: adversarial | verdict: pre_existing_

## Sources

| agent | executor | model | effort | tokens | raised | status |
| --- | --- | --- | --- | --- | --- | --- |
| lenses | claude | claude-opus-5-5 (requested opus) | high | 2004836 | 1 | ok |
