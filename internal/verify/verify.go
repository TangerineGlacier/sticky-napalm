// Package verify checks that a token really belongs to a username before a
// Profile is saved.
package verify

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/TangerineGlacier/sticky-napalm/internal/store"
)

var client = &http.Client{Timeout: 10 * time.Second}

// Token asks the Provider's API who owns token and compares it to p.Username.
func Token(p store.Profile, token string) error {
	var req *http.Request
	var err error
	switch p.Provider {
	case store.GitHub:
		api := "https://api.github.com/user"
		if !strings.EqualFold(p.Host, "github.com") {
			api = "https://" + p.Host + "/api/v3/user" // GitHub Enterprise
		}
		req, err = http.NewRequest("GET", api, nil)
		if err == nil {
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Accept", "application/vnd.github+json")
		}
	case store.GitLab:
		req, err = http.NewRequest("GET", "https://"+p.Host+"/api/v4/user", nil)
		if err == nil {
			req.Header.Set("PRIVATE-TOKEN", token)
		}
	default:
		return fmt.Errorf("unknown provider %q", p.Provider)
	}
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "sticky-napalm")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach %s: %w", p.Host, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("%s rejected the token (401)", p.Host)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %s", p.Host, resp.Status)
	}
	var who struct {
		Login    string `json:"login"`    // GitHub
		Username string `json:"username"` // GitLab
	}
	if err := json.NewDecoder(resp.Body).Decode(&who); err != nil {
		return fmt.Errorf("unexpected reply from %s: %w", p.Host, err)
	}
	got := who.Login
	if got == "" {
		got = who.Username
	}
	if !strings.EqualFold(got, p.Username) {
		return fmt.Errorf("token belongs to %q, not %q", got, p.Username)
	}
	return nil
}
