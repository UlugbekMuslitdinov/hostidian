# Goal
- OAuth 2.1 server in front of /api/mcp for ChatGPT, Claude.ai and other MCP clients

## Correct only if
- RFC 9728 / RFC 8414 metadata at the paths clients probe
- 401 from /api/mcp sends WWW-Authenticate with resource_metadata
- RFC 7591 dynamic registration works for ChatGPT/Claude
- PKCE S256 required
- redirect_uri matched exactly
- codes single-use and expiring
- token endpoint: form-encoded, RFC 6749 error JSON, CORS where needed
- refresh tokens correct if issued (or omission is safe)
- resource/audience handled
- login -> consent flow in web UI works, CSRF-safe
- Caddy routes well-known and oauth paths to the API
- docs/mcp.md matches the code

- Finding nothing is a valid answer
