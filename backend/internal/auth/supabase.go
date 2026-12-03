package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SupabaseAuth delegates password verification and access-token validation to
// the configured project's Auth service. No administrative key is needed.
type SupabaseAuth struct {
	baseURL, publicKey string
	client             *http.Client
}

type SupabaseIdentity struct {
	ID               uuid.UUID  `json:"id"`
	Email            string     `json:"email"`
	EmailConfirmedAt *time.Time `json:"email_confirmed_at"`
	IsAnonymous      bool       `json:"is_anonymous"`
}

type SupabaseSession struct {
	AccessToken string `json:"access_token"`
}

func NewSupabaseAuth(baseURL, publicKey string) (*SupabaseAuth, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || publicKey == "" {
		return nil, errors.New("configuração Supabase Auth inválida")
	}
	return &SupabaseAuth{baseURL: u.String(), publicKey: publicKey, client: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (s *SupabaseAuth) request(ctx context.Context, method, path, token string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.baseURL+"/auth/v1"+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("apikey", s.publicKey)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return errors.New("serviço de autenticação indisponível")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New("autenticação recusada")
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

func (s *SupabaseAuth) SignIn(ctx context.Context, email, password string) (string, error) {
	var session SupabaseSession
	err := s.request(ctx, http.MethodPost, "/token?grant_type=password", "", map[string]string{"email": email, "password": password}, &session)
	if err != nil || session.AccessToken == "" {
		return "", errors.New("credenciais inválidas ou serviço indisponível")
	}
	return session.AccessToken, nil
}

func (s *SupabaseAuth) Verify(ctx context.Context, token string) (*SupabaseIdentity, error) {
	if token == "" || len(token) > 8192 {
		return nil, errors.New("sessão inválida")
	}
	var user SupabaseIdentity
	if err := s.request(ctx, http.MethodGet, "/user", token, nil, &user); err != nil {
		return nil, err
	}
	if user.ID == uuid.Nil || user.EmailConfirmedAt == nil || user.IsAnonymous || user.Email == "" {
		return nil, errors.New("identidade não confirmada")
	}
	return &user, nil
}

func (s *SupabaseAuth) SignOut(ctx context.Context, token string) error {
	return s.request(ctx, http.MethodPost, "/logout?scope=local", token, nil, nil)
}
