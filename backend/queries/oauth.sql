-- OAuth authorization codes (docs/mcp.md). Only the SHA-256 of a code is stored.

-- Expired codes are swept on every insert, so the table only ever holds a few minutes' worth.
-- name: InsertOAuthCode :exec
WITH gc AS (DELETE FROM oauth_codes WHERE expires_at < now())
INSERT INTO oauth_codes (code_hash, user_id, client_id, redirect_uri, code_challenge, scope, workspace_id, expires_at)
VALUES (@code_hash, @user_id, @client_id, @redirect_uri, @code_challenge, @scope, @workspace_id, now() + interval '5 minutes');

-- Redeems a code: it is deleted whether or not the rest of the exchange succeeds (single use).
-- name: ConsumeOAuthCode :one
DELETE FROM oauth_codes WHERE code_hash = @code_hash AND expires_at > now()
RETURNING user_id, client_id, redirect_uri, code_challenge, scope, workspace_id;
