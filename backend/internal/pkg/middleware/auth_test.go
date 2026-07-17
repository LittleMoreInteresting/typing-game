package middleware

import (
	"context"
	stdhttp "net/http"
	"testing"
	"time"

	"typemaster/internal/biz"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

// mockHTTPTransporter implements kratoshttp.Transporter for tests.
type mockHTTPTransporter struct {
	req *stdhttp.Request
}

func (m *mockHTTPTransporter) Kind() transport.Kind            { return transport.KindHTTP }
func (m *mockHTTPTransporter) Endpoint() string                { return "http://localhost:8000" }
func (m *mockHTTPTransporter) Operation() string               { return "/test" }
func (m *mockHTTPTransporter) RequestHeader() transport.Header { return nil }
func (m *mockHTTPTransporter) ReplyHeader() transport.Header   { return nil }
func (m *mockHTTPTransporter) Request() *stdhttp.Request       { return m.req }
func (m *mockHTTPTransporter) PathTemplate() string            { return "" }

const testSecret = "test-secret"

// runMiddleware executes JWTAuth with the given Authorization header and
// returns the context values the middleware injected.
func runMiddleware(t *testing.T, authHeader string) (userID any, role any) {
	t.Helper()
	req, err := stdhttp.NewRequest(stdhttp.MethodGet, "/test", nil)
	if err != nil {
		t.Fatal(err)
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	ctx := transport.NewServerContext(context.Background(), &mockHTTPTransporter{req: req})

	handler := JWTAuth(testSecret)(middleware.Handler(func(ctx context.Context, req any) (any, error) {
		userID = ctx.Value(UserInfoKey{})
		role = ctx.Value(RoleInfoKey{})
		return nil, nil
	}))
	if _, err := handler(ctx, nil); err != nil {
		t.Fatalf("middleware returned error: %v", err)
	}
	return userID, role
}

func validToken(t *testing.T) string {
	t.Helper()
	token, err := biz.GenerateToken(42, "alice", "user", testSecret, 1)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestJWTAuthValidToken(t *testing.T) {
	userID, role := runMiddleware(t, "Bearer "+validToken(t))
	if userID != int64(42) {
		t.Errorf("expected user id 42, got %v (%T)", userID, userID)
	}
	if role != "user" {
		t.Errorf("expected role user, got %v", role)
	}
}

func TestJWTAuthNoHeader(t *testing.T) {
	userID, role := runMiddleware(t, "")
	if userID != nil || role != nil {
		t.Error("expected no user info injected without Authorization header")
	}
}

func TestJWTAuthMalformedHeader(t *testing.T) {
	cases := []string{
		"NotBearer " + validToken(t),
		"Bearer",        // scheme only, no token
		validToken(t),   // missing scheme entirely
		"Bearer ",       // empty token
	}
	for _, header := range cases {
		userID, role := runMiddleware(t, header)
		if userID != nil || role != nil {
			t.Errorf("header %q: expected no user info injected", header)
		}
	}
}

func TestJWTAuthWrongSecret(t *testing.T) {
	token, err := biz.GenerateToken(42, "alice", "user", "another-secret", 1)
	if err != nil {
		t.Fatal(err)
	}
	userID, role := runMiddleware(t, "Bearer "+token)
	if userID != nil || role != nil {
		t.Error("expected no user info for token signed with wrong secret")
	}
}

func TestJWTAuthExpiredToken(t *testing.T) {
	// Negative expiry offset produces an already-expired token.
	token, err := biz.GenerateToken(1, "ghost", "user", testSecret, -1)
	if err != nil {
		t.Fatal(err)
	}
	userID, role := runMiddleware(t, "Bearer "+token)
	if userID != nil || role != nil {
		t.Error("expected no user info for expired token")
	}
}

func TestJWTAuthAlgNoneRejected(t *testing.T) {
	// Hand-crafted alg=none token (header.payload. with no signature).
	// Claims: user_id=42, role=admin, far-future exp.
	header := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0"                          // {"alg":"none","typ":"JWT"}
	payload := "eyJ1c2VyX2lkIjo0Miwicm9sZSI6ImFkbWluIiwiZXhwIjo0MTAyNDQ0ODAwfQ" // {"user_id":42,"role":"admin","exp":4102444800}
	token := header + "." + payload + "."

	userID, role := runMiddleware(t, "Bearer "+token)
	if userID != nil || role != nil {
		t.Error("alg=none token must be rejected")
	}
}

func TestJWTAuthDoesNotBlockRequest(t *testing.T) {
	// Even with an invalid token, the request reaches the handler (the
	// handler layer decides whether auth is required).
	called := false
	req, _ := stdhttp.NewRequest(stdhttp.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer garbage")
	ctx := transport.NewServerContext(context.Background(), &mockHTTPTransporter{req: req})
	handler := JWTAuth(testSecret)(middleware.Handler(func(ctx context.Context, req any) (any, error) {
		called = true
		return nil, nil
	}))
	if _, err := handler(ctx, nil); err != nil {
		t.Fatalf("middleware returned error: %v", err)
	}
	if !called {
		t.Error("handler was not invoked")
	}
}

func TestParseTokenRoundTrip(t *testing.T) {
	token, err := biz.GenerateToken(7, "bob", "admin", testSecret, 24)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := biz.ParseToken(token, testSecret)
	if err != nil {
		t.Fatalf("expected valid token, got %v", err)
	}
	if claims.UserID != 7 || claims.Username != "bob" || claims.Role != "admin" {
		t.Errorf("unexpected claims: %+v", claims)
	}
	if time.Until(claims.ExpiresAt.Time) <= 0 {
		t.Error("expected token to expire in the future")
	}
}
