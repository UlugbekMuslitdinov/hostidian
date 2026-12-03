-- +goose Up
-- +goose StatementBegin

-- Single-use OAuth authorization codes for MCP clients such as ChatGPT (docs/mcp.md). A redeemed code becomes an
-- ordinary api_tokens row. Clients are not stored: their client_id is a signed copy of their registration.
CREATE TABLE oauth_codes (
    code_hash      bytea PRIMARY KEY,                                         -- SHA-256 of the code
    user_id        uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client_id      text        NOT NULL,
    redirect_uri   text        NOT NULL,
    code_challenge text        NOT NULL,                                      -- PKCE S256
    scope          text        NOT NULL CHECK (scope IN ('read', 'write')),
    workspace_id   uuid        REFERENCES workspaces(id) ON DELETE CASCADE,   -- NULL = all of the user's workspaces
    expires_at     timestamptz NOT NULL
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS oauth_codes;
-- +goose StatementEnd
