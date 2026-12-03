package httpapi_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// TestOAuthConnectFlow walks the sign-in an MCP client such as ChatGPT performs: discovery, registration,
// login redirect, consent, code exchange, and then the MCP endpoint with the issued token.
func TestOAuthConnectFlow(t *testing.T) {
	e, _ := mcpEnv(t)
	admin, ws := e.setupAdmin()
	anon := e.client()

	getJSON := func(path string) map[string]any {
		t.Helper()
		res, err := http.Get(e.ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var m map[string]any
		if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&m) != nil {
			t.Fatalf("GET %s = %d", path, res.StatusCode)
		}
		return m
	}
	prm := getJSON("/.well-known/oauth-protected-resource/api/mcp")
	if prm["resource"] != publicURL+"/api/mcp" || prm["authorization_servers"].([]any)[0] != publicURL {
		t.Fatalf("resource metadata = %v", prm)
	}
	if as := getJSON("/.well-known/oauth-authorization-server"); as["token_endpoint"] != publicURL+"/api/oauth/token" {
		t.Fatalf("server metadata = %v", as)
	}

	// registration: https (or loopback http) redirect URIs only
	anon.mustStatus(anon.post("/oauth/register", map[string]any{"redirect_uris": []string{"http://evil.test/cb"}}), 400)
	reg := anon.mustStatus(anon.post("/oauth/register", map[string]any{
		"client_name": "ChatGPT", "redirect_uris": []string{"https://chatgpt.com/cb"},
	}), 201).m()
	clientID := reg["client_id"].(string)

	verifier := strings.Repeat("v", 50)
	sum := sha256.Sum256([]byte(verifier))
	authz := url.Values{
		"client_id": {clientID}, "redirect_uri": {"https://chatgpt.com/cb"}, "response_type": {"code"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
		"state": {"xyz"}, "scope": {"read write"}, "resource": {publicURL + "/api/mcp"},
	}
	form := func(c *client, extra url.Values, mods ...func(*http.Request)) *resp {
		t.Helper()
		v := url.Values{}
		for k, val := range authz {
			v[k] = val
		}
		for k, val := range extra {
			v[k] = val
		}
		mods = append([]func(*http.Request){func(r *http.Request) { r.Header.Set("Content-Type", "application/x-www-form-urlencoded") }}, mods...)
		return c.request("POST", "/oauth/authorize", v.Encode(), mods...)
	}
	redirectParams := func(r *resp) url.Values {
		t.Helper()
		u, err := url.Parse(r.header.Get("Location"))
		if r.status != http.StatusSeeOther || err != nil || u.Host != "chatgpt.com" {
			t.Fatalf("not a redirect to the client: %d %q", r.status, r.header.Get("Location"))
		}
		return u.Query()
	}

	// not signed in: off to the login page, which comes back here
	r := anon.mustStatus(anon.get("/oauth/authorize?"+authz.Encode()), 302)
	if loc := r.header.Get("Location"); !strings.HasPrefix(loc, publicURL+"/login?next=%2Fapi%2Foauth%2Fauthorize%3F") {
		t.Fatalf("login redirect = %q", loc)
	}
	// an unknown client is never redirected to
	bad := url.Values{"client_id": {"forged.sig"}, "redirect_uri": {"https://evil.test/cb"}}
	if r := admin.get("/oauth/authorize?" + bad.Encode()); r.status != 400 || r.header.Get("Location") != "" {
		t.Fatalf("unknown client = %d %q", r.status, r.header.Get("Location"))
	}
	// a registered client's redirect_uri must match exactly
	for _, uri := range []string{"https://chatgpt.com/cb/x", "https://chatgpt.com/cb?a=1", "https://evil.test/cb"} {
		v := url.Values{"redirect_uri": {uri}}
		for k, val := range authz {
			if k != "redirect_uri" {
				v[k] = val
			}
		}
		if r := admin.get("/oauth/authorize?" + v.Encode()); r.status != 400 || r.header.Get("Location") != "" {
			t.Fatalf("redirect_uri %q = %d %q", uri, r.status, r.header.Get("Location"))
		}
	}
	// a bad request from a registered client is shown, not redirected, before anyone has signed in (no open redirect)
	noType := url.Values{"client_id": {clientID}, "redirect_uri": {"https://chatgpt.com/cb"}}
	if r := anon.get("/oauth/authorize?" + noType.Encode()); r.status != 400 || r.header.Get("Location") != "" {
		t.Fatalf("missing response_type = %d %q", r.status, r.header.Get("Location"))
	}
	// signed in: the consent page
	if r := admin.mustStatus(admin.get("/oauth/authorize?"+authz.Encode()), 200); !strings.Contains(string(r.body), "Connect ChatGPT to Hostidian?") {
		t.Fatalf("consent page: %s", r.body)
	}
	// the consent form is CSRF-protected
	admin.mustStatus(form(admin, url.Values{"decision": {"allow"}}, func(r *http.Request) { r.Header.Set("Origin", "http://evil.test") }), 403)
	// deny
	if q := redirectParams(form(admin, url.Values{"decision": {"deny"}})); q.Get("error") != "access_denied" || q.Get("state") != "xyz" {
		t.Fatalf("deny = %v", q)
	}
	// allow, write, restricted to the workspace
	q := redirectParams(form(admin, url.Values{"decision": {"allow"}, "grant_scope": {"write"}, "workspace_id": {ws.String()}}))
	if q.Get("code") == "" || q.Get("state") != "xyz" || q.Get("iss") != publicURL {
		t.Fatalf("allow = %v", q)
	}

	exchange := func(verifier string) *resp {
		t.Helper()
		body := url.Values{
			"grant_type": {"authorization_code"}, "code": {q.Get("code")}, "client_id": {clientID},
			"redirect_uri": {"https://chatgpt.com/cb"}, "code_verifier": {verifier},
		}
		return anon.request("POST", "/oauth/token", body.Encode(), func(r *http.Request) {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Del("Origin")
		})
	}
	tok := anon.mustStatus(exchange(verifier), 200).m()
	if tok["token_type"] != "Bearer" || tok["scope"] != "write" || !strings.HasPrefix(tok["access_token"].(string), "hst_") {
		t.Fatalf("token = %v", tok)
	}
	if r := exchange(verifier); r.status != 400 || r.m()["error"] != "invalid_grant" {
		t.Fatalf("replayed code = %d %s", r.status, r.body)
	}

	// the token works on /api/mcp and shows up (revocable) among the user's access tokens
	a := connectAgent(t, e, tok["access_token"].(string))
	if got := ids(a.must("list_workspaces", nil)["workspaces"], "id"); len(got) != 1 || got[0] != ws.String() {
		t.Fatalf("workspaces = %v", got)
	}
	list := admin.mustStatus(admin.get("/auth/tokens"), 200).list()
	if len(list) != 1 || list[0]["name"] != "ChatGPT" || list[0]["scope"] != "write" {
		t.Fatalf("tokens = %v", list)
	}
}

// TestOAuthCodeNeedsTheVerifier checks PKCE: a stolen code is useless without the verifier, and is burnt by the attempt.
func TestOAuthCodeNeedsTheVerifier(t *testing.T) {
	e, _ := mcpEnv(t)
	admin, _ := e.setupAdmin()
	reg := admin.mustStatus(admin.post("/oauth/register", map[string]any{"redirect_uris": []string{"https://chatgpt.com/cb"}}), 201).m()
	sum := sha256.Sum256([]byte(strings.Repeat("a", 43)))
	authz := url.Values{
		"client_id": {reg["client_id"].(string)}, "response_type": {"code"}, "decision": {"allow"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
	}
	r := admin.mustStatus(admin.request("POST", "/oauth/authorize", authz.Encode(), func(r *http.Request) {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}), 303)
	u, _ := url.Parse(r.header.Get("Location"))
	post := func(verifier string) int {
		body := url.Values{"grant_type": {"authorization_code"}, "code": {u.Query().Get("code")}, "client_id": {reg["client_id"].(string)}, "code_verifier": {verifier}}
		res, err := http.Post(e.ts.URL+"/api/oauth/token", "application/x-www-form-urlencoded", strings.NewReader(body.Encode()))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, res.Body)
		res.Body.Close()
		return res.StatusCode
	}
	if got := post(strings.Repeat("b", 43)); got != 400 {
		t.Fatalf("wrong verifier = %d", got)
	}
	if got := post(strings.Repeat("a", 43)); got != 400 {
		t.Fatalf("code reused after a failed attempt = %d", got)
	}
}
