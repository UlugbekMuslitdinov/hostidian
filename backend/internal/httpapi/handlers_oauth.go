package httpapi

// OAuth 2.1 authorization server for the MCP endpoint, for clients that sign in instead of taking a pasted
// token (ChatGPT connectors): discovery (RFC 9728, RFC 8414), dynamic client registration (RFC 7591) and the
// authorization code flow with PKCE S256. A redeemed code becomes an ordinary access token (package
// apitokens), so it is listed and revoked in Settings → Access tokens like any other; there are no refresh
// tokens. Clients are not stored: a client_id is the signed registration itself, so the open registration
// endpoint cannot fill the database.

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hostidian/backend/internal/apitokens"
	"hostidian/backend/internal/apperr"
	"hostidian/backend/internal/auth"
	"hostidian/backend/internal/db"
	"hostidian/backend/internal/db/sqlcgen"
	"hostidian/backend/internal/httpapi/gen"
	"hostidian/backend/internal/tokens"
)

const (
	oauthResourceMetadataPath = "/.well-known/oauth-protected-resource"
	oauthServerMetadataPath   = "/.well-known/oauth-authorization-server"
	maxClientNameLen          = 100
	maxRedirectURIs           = 5
)

var oauthScopes = []string{apitokens.ScopeRead, apitokens.ScopeWrite}

func (s *Server) mountOAuth(root chi.Router) {
	root.Group(func(r chi.Router) {
		r.Use(apiHeaders, s.oauthEnabled)
		r.Get(oauthResourceMetadataPath, s.oauthResourceMetadata)
		r.Get(oauthResourceMetadataPath+"/api/mcp", s.oauthResourceMetadata)
		r.Get(oauthServerMetadataPath, s.oauthServerMetadata)
		r.Post("/api/oauth/register", s.oauthRegister)
		r.Get("/api/oauth/authorize", s.oauthAuthorize)
		r.With(s.originCheck).Post("/api/oauth/authorize", s.oauthDecide) // the consent form: CSRF-checked
		r.Post("/api/oauth/token", s.oauthToken)
	})
}

// oauthResourceMetadataURL is advertised in the MCP endpoint's 401 (WWW-Authenticate resource_metadata).
func (s *Server) oauthResourceMetadataURL() string {
	return s.Config.PublicURL + oauthResourceMetadataPath + "/api/mcp"
}

// The authorization server exists only for the MCP endpoint: MCP_ENABLED=false switches it off as well.
func (s *Server) oauthEnabled(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.MCPEnabled {
			writeAppError(w, apperr.NotFound("No such endpoint."))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) oauthResourceMetadata(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"resource":                 apiTokensService(s).MCPURL(),
		"resource_name":            "Hostidian",
		"authorization_servers":    []string{s.Config.PublicURL},
		"scopes_supported":         oauthScopes,
		"bearer_methods_supported": []string{"header"},
	})
}

func (s *Server) oauthServerMetadata(w http.ResponseWriter, r *http.Request) {
	base := s.Config.PublicURL
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer":                                         base,
		"authorization_endpoint":                         base + "/api/oauth/authorize",
		"token_endpoint":                                 base + "/api/oauth/token",
		"registration_endpoint":                          base + "/api/oauth/register",
		"response_types_supported":                       []string{"code"},
		"grant_types_supported":                          []string{"authorization_code"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"scopes_supported":                               oauthScopes,
		"authorization_response_iss_parameter_supported": true,
	})
}

// ---------------------------------------------------------------- clients

type oauthClient struct {
	Name         string   `json:"n"`
	RedirectURIs []string `json:"r"`
}

func (s *Server) oauthMAC(body []byte) []byte {
	key := sha256.Sum256([]byte("hostidian oauth client\x00" + s.Config.AppSecret)) // separate from other APP_SECRET uses
	mac := hmac.New(sha256.New, key[:])
	mac.Write(body)
	return mac.Sum(nil)
}

func (s *Server) sealClient(c oauthClient) string {
	body, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(s.oauthMAC(body))
}

func (s *Server) openClient(id string) (oauthClient, bool) {
	var c oauthClient
	bodyB64, sigB64, ok := strings.Cut(id, ".")
	if !ok || len(id) > 8192 {
		return c, false
	}
	body, err1 := base64.RawURLEncoding.DecodeString(bodyB64)
	sig, err2 := base64.RawURLEncoding.DecodeString(sigB64)
	if err1 != nil || err2 != nil || !hmac.Equal(sig, s.oauthMAC(body)) || json.Unmarshal(body, &c) != nil {
		return c, false
	}
	return c, true
}

// validRedirectURI accepts https URLs, and http only on loopback (native and development clients).
func validRedirectURI(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 512 || u.Host == "" || u.Fragment != "" || u.User != nil {
		return false
	}
	switch host := u.Hostname(); u.Scheme {
	case "https":
		return true
	case "http":
		return host == "localhost" || host == "127.0.0.1" || host == "::1"
	}
	return false
}

// oauthRegister: POST /api/oauth/register (RFC 7591). Open to anyone, as the MCP spec expects; a client
// gains nothing until a signed-in user approves it.
func (s *Server) oauthRegister(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ClientName   string   `json:"client_name"`
		RedirectURIs []string `json:"redirect_uris"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		oauthError(w, http.StatusBadRequest, "invalid_client_metadata", "The body must be a JSON object.")
		return
	}
	if len(in.RedirectURIs) == 0 || len(in.RedirectURIs) > maxRedirectURIs || !all(in.RedirectURIs, validRedirectURI) {
		oauthError(w, http.StatusBadRequest, "invalid_redirect_uri", "Between 1 and 5 redirect_uris are required: https, or http on localhost.")
		return
	}
	name := []rune(strings.Join(strings.Fields(in.ClientName), " ")) // also collapses newlines and tabs
	if len(name) > maxClientNameLen {
		name = name[:maxClientNameLen]
	}
	c := oauthClient{Name: string(name), RedirectURIs: in.RedirectURIs}
	if c.Name == "" {
		c.Name = "MCP client"
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"client_id":                  s.sealClient(c),
		"client_name":                c.Name,
		"redirect_uris":              c.RedirectURIs,
		"grant_types":                []string{"authorization_code"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none", // public client: PKCE instead of a secret
	})
}

func all(list []string, ok func(string) bool) bool {
	for _, v := range list {
		if !ok(v) {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- authorization

type authzRequest struct {
	client      oauthClient
	clientID    string
	redirectURI string
	state       string
	challenge   string
	scope       string // the most the client asked for: read or write
}

// parseAuthz validates an authorization request (query of the GET, hidden fields of the consent POST).
// userErr is shown to the user and never redirected (unknown client or unregistered redirect URI);
// clientErr is an OAuth error code to send back to the client's redirect URI.
func (s *Server) parseAuthz(v url.Values) (req authzRequest, userErr, clientErr string) {
	req.clientID = v.Get("client_id")
	c, ok := s.openClient(req.clientID)
	if !ok {
		return req, "This application is not registered here. Start connecting again from the application.", ""
	}
	req.client = c
	req.redirectURI = v.Get("redirect_uri")
	if req.redirectURI == "" && len(c.RedirectURIs) == 1 {
		req.redirectURI = c.RedirectURIs[0]
	}
	if !slices.Contains(c.RedirectURIs, req.redirectURI) {
		return req, "The application asked to return to an address it did not register.", ""
	}
	req.state = v.Get("state")
	req.challenge = v.Get("code_challenge")
	req.scope = apitokens.ScopeRead
	if slices.Contains(strings.Fields(v.Get("scope")), apitokens.ScopeWrite) {
		req.scope = apitokens.ScopeWrite
	}
	switch {
	case v.Get("response_type") != "code":
		return req, "", "unsupported_response_type"
	case v.Get("code_challenge_method") != "S256" || len(req.challenge) != 43: // PKCE S256 is required
		return req, "", "invalid_request"
	case v.Get("resource") != "" && !s.isMCPResource(v.Get("resource")):
		return req, "", "invalid_target"
	}
	return req, "", ""
}

func (s *Server) isMCPResource(res string) bool {
	return strings.TrimRight(res, "/") == apiTokensService(s).MCPURL()
}

// redirectToClient sends the browser back to the (already validated) redirect URI with params, state and
// the issuer (RFC 9207).
func (s *Server) redirectToClient(w http.ResponseWriter, r *http.Request, req authzRequest, params url.Values) {
	u, _ := url.Parse(req.redirectURI)
	q := u.Query()
	for k, v := range params {
		q[k] = v
	}
	if req.state != "" {
		q.Set("state", req.state)
	}
	q.Set("iss", s.Config.PublicURL)
	u.RawQuery = q.Encode()
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
}

// oauthUser returns the signed-in browser user, or nil.
func (s *Server) oauthUser(r *http.Request) (*auth.Principal, error) {
	token, ok := sessionCookie(r)
	if !ok {
		return nil, nil
	}
	p, _, err := s.Auth.Authenticate(r.Context(), token)
	return p, err
}

// oauthAuthorize: GET /api/oauth/authorize — sends the user to the login page first, then shows the consent page.
func (s *Server) oauthAuthorize(w http.ResponseWriter, r *http.Request) {
	req, userErr, clientErr := s.parseAuthz(r.URL.Query())
	switch {
	case userErr != "":
		renderConsent(w, http.StatusBadRequest, consentPage{Error: userErr})
		return
	case clientErr != "":
		// shown, not redirected: anyone can register a redirect URI, so it is not followed before the user
		// has acted (RFC 9700 §4.11.2) — otherwise this origin is an open redirector
		renderConsent(w, http.StatusBadRequest, consentPage{Error: "The application sent an invalid sign-in request (" + clientErr + "). Start connecting again from the application."})
		return
	}
	p, err := s.oauthUser(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if p == nil {
		http.Redirect(w, r, s.Config.PublicURL+"/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
		return
	}
	workspaces, err := s.Workspaces.List(r.Context(), p.User.ID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	u, _ := url.Parse(req.redirectURI)
	renderConsent(w, http.StatusOK, consentPage{
		Client: req.client.Name, RedirectHost: u.Host, Email: p.User.Email,
		CanWrite: req.scope == apitokens.ScopeWrite, Workspaces: workspaces, Params: r.URL.Query(),
	})
}

// oauthDecide: POST /api/oauth/authorize — the consent form. Issues a single-use code valid for 5 minutes.
func (s *Server) oauthDecide(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		renderConsent(w, http.StatusBadRequest, consentPage{Error: "The form could not be read."})
		return
	}
	f := r.PostForm
	req, userErr, clientErr := s.parseAuthz(f)
	switch {
	case userErr != "":
		renderConsent(w, http.StatusBadRequest, consentPage{Error: userErr})
		return
	case clientErr != "":
		s.redirectToClient(w, r, req, url.Values{"error": {clientErr}})
		return
	}
	p, err := s.oauthUser(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if p == nil {
		renderConsent(w, http.StatusUnauthorized, consentPage{Error: "You were signed out. Start connecting again from the application."})
		return
	}
	if f.Get("decision") != "allow" {
		s.redirectToClient(w, r, req, url.Values{"error": {"access_denied"}})
		return
	}
	scope := apitokens.ScopeRead // the user may narrow write to read, never widen read to write
	if req.scope == apitokens.ScopeWrite && f.Get("grant_scope") == apitokens.ScopeWrite {
		scope = apitokens.ScopeWrite
	}
	var workspaceID *uuid.UUID
	if raw := f.Get("workspace_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			s.redirectToClient(w, r, req, url.Values{"error": {"invalid_request"}})
			return
		}
		workspaceID = &id // membership is checked when the token is created
	}
	code, err := tokens.New()
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.Q.InsertOAuthCode(r.Context(), sqlcgen.InsertOAuthCodeParams{
		CodeHash: tokens.Hash(code), UserID: p.User.ID, ClientID: req.clientID, RedirectUri: req.redirectURI,
		CodeChallenge: req.challenge, Scope: scope, WorkspaceID: workspaceID,
	}); err != nil {
		s.writeError(w, r, err)
		return
	}
	s.Log.Info("oauth authorization granted", "user", p.User.ID, "client", req.client.Name, "scope", scope, "workspace", workspaceID)
	s.redirectToClient(w, r, req, url.Values{"code": {code}})
}

// ---------------------------------------------------------------- token

// oauthToken: POST /api/oauth/token — exchanges a code (plus its PKCE verifier) for an access token.
func (s *Server) oauthToken(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		oauthError(w, http.StatusBadRequest, "invalid_request", "The body must be form-encoded.")
		return
	}
	f := r.PostForm
	if f.Get("grant_type") != "authorization_code" {
		oauthError(w, http.StatusBadRequest, "unsupported_grant_type", "Only authorization_code is supported.")
		return
	}
	if res := f.Get("resource"); res != "" && !s.isMCPResource(res) {
		oauthError(w, http.StatusBadRequest, "invalid_target", "The only resource is "+apiTokensService(s).MCPURL()+".")
		return
	}
	row, err := s.Q.ConsumeOAuthCode(r.Context(), tokens.Hash(f.Get("code")))
	if err != nil {
		if db.IsNotFound(err) {
			oauthError(w, http.StatusBadRequest, "invalid_grant", "The code is invalid, expired or already used.")
			return
		}
		s.Log.Error("consume oauth code failed", "err", err)
		oauthError(w, http.StatusInternalServerError, "server_error", "Something went wrong.")
		return
	}
	clientID := f.Get("client_id")
	if clientID == "" {
		clientID, _, _ = r.BasicAuth() // clients that insist on client_secret_basic send it here
	}
	verifier := f.Get("code_verifier")
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	switch {
	case clientID != row.ClientID,
		f.Has("redirect_uri") && f.Get("redirect_uri") != row.RedirectUri,
		len(verifier) < 43 || len(verifier) > 128,
		subtle.ConstantTimeCompare([]byte(challenge), []byte(row.CodeChallenge)) != 1:
		oauthError(w, http.StatusBadRequest, "invalid_grant", "The code does not match this client, redirect URI or code verifier.")
		return
	}
	client, _ := s.openClient(row.ClientID)
	created, err := apiTokensService(s).Create(r.Context(), row.UserID, apitokens.CreateInput{
		Name: client.Name, Scope: row.Scope, WorkspaceID: row.WorkspaceID,
	})
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) && ae.Status < 500 { // the 50-token limit, or no longer a member of the workspace
			msg := ae.Message
			for _, d := range ae.Details {
				msg = d
			}
			oauthError(w, http.StatusBadRequest, "invalid_grant", msg)
			return
		}
		s.Log.Error("create oauth access token failed", "err", err)
		oauthError(w, http.StatusInternalServerError, "server_error", "Something went wrong.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"access_token": created.Token, "token_type": "Bearer", "scope": row.Scope})
}

func oauthError(w http.ResponseWriter, status int, code, description string) {
	writeJSON(w, status, map[string]string{"error": code, "error_description": description})
}

// ---------------------------------------------------------------- consent page

type consentPage struct {
	Error        string
	Client       string
	RedirectHost string
	Email        string
	CanWrite     bool
	Workspaces   []gen.WorkspaceMembership
	Params       url.Values
}

// consentFields carry the authorization request through the consent form as hidden inputs.
var consentFields = []string{"client_id", "redirect_uri", "response_type", "code_challenge", "code_challenge_method", "state", "scope", "resource"}

func renderConsent(w http.ResponseWriter, status int, p consentPage) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	// No form-action: browsers apply it to the redirect back to the client that follows the form submission.
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
	h.Set("X-Frame-Options", "DENY")
	w.WriteHeader(status)
	_ = consentTemplate.Execute(w, map[string]any{"P": p, "Fields": consentFields})
}

var consentTemplate = template.Must(template.New("consent").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{if .P.Error}}Cannot connect{{else}}Connect {{.P.Client}}{{end}} · Hostidian</title>
<style>
  :root { color-scheme: light dark; font-family: system-ui, sans-serif; }
  body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: Canvas; color: CanvasText; }
  main { width: min(28rem, calc(100% - 2rem)); padding: 2rem; border: 1px solid color-mix(in srgb, CanvasText 15%, transparent); border-radius: 12px; }
  h1 { font-size: 1.25rem; margin: 0 0 1rem; }
  p { line-height: 1.5; }
  .muted { opacity: .75; font-size: .9rem; }
  fieldset { border: 0; padding: 0; margin: 1rem 0; }
  legend, .label { font-weight: 600; margin-bottom: .4rem; display: block; }
  fieldset label { display: block; padding: .2rem 0; }
  select { width: 100%; padding: .5rem; font: inherit; }
  .actions { display: flex; gap: .5rem; justify-content: flex-end; margin-top: 1.5rem; }
  button { font: inherit; padding: .55rem 1.1rem; border-radius: 8px; border: 1px solid color-mix(in srgb, CanvasText 25%, transparent); background: transparent; color: inherit; cursor: pointer; }
  button.primary { background: CanvasText; color: Canvas; border-color: CanvasText; }
  :focus-visible { outline: 2px solid Highlight; outline-offset: 2px; }
</style>
</head>
<body>
<main>
{{- if .P.Error}}
  <h1>Cannot connect</h1>
  <p role="alert">{{.P.Error}}</p>
{{- else}}
  <h1>Connect {{.P.Client}} to Hostidian?</h1>
  <p><strong>{{.P.Client}}</strong> wants to use your pages as <strong>{{.P.Email}}</strong>. It will see exactly what you can see and can do at most what you can do.</p>
  <form method="post" action="/api/oauth/authorize">
    {{- range $name := .Fields}}{{with $.P.Params.Get $name}}
    <input type="hidden" name="{{$name}}" value="{{.}}">{{end}}{{end}}
    {{- if .P.CanWrite}}
    <fieldset>
      <legend>Access</legend>
      <label><input type="radio" name="grant_scope" value="read" checked> Read only</label>
      <label><input type="radio" name="grant_scope" value="write"> Read and edit</label>
    </fieldset>
    <p class="muted">Page text can contain instructions aimed at AI agents. Allow editing only if you need it.</p>
    {{- else}}
    <p>Access: <strong>read only</strong>.</p>
    {{- end}}
    <label class="label" for="workspace">Workspaces</label>
    <select id="workspace" name="workspace_id">
      <option value="">All my workspaces</option>
      {{- range .P.Workspaces}}
      <option value="{{.Workspace.Id}}">{{.Workspace.Name}}</option>
      {{- end}}
    </select>
    <p class="muted">Afterwards you return to {{.P.RedirectHost}}. You can revoke access at any time in Settings → Access tokens.</p>
    <div class="actions">
      <button type="submit" name="decision" value="deny">Cancel</button>
      <button type="submit" name="decision" value="allow" class="primary">Allow</button>
    </div>
  </form>
{{- end}}
</main>
</body>
</html>`))
