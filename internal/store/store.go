// Package store keeps Profiles on disk and their tokens in the macOS Keychain.
//
// Layout (under $XDG_CONFIG_HOME/sticky or ~/.config/sticky):
//
//	profiles.json  every Profile, without tokens
//	active         the Active Profile: line 1 name, line 2 provider (read by the prompt segment)
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/zalando/go-keyring"
)

const keychainService = "sticky-napalm"

type Provider string

const (
	GitHub Provider = "github"
	GitLab Provider = "gitlab"
)

// DefaultHost is the git host a Provider uses unless the Profile overrides it.
func (p Provider) DefaultHost() string {
	if p == GitLab {
		return "gitlab.com"
	}
	return "github.com"
}

type Profile struct {
	Name       string   `json:"name"`
	Provider   Provider `json:"provider"`
	Host       string   `json:"host"`
	Username   string   `json:"username"`
	CommitName string   `json:"commit_name"`
	Email      string   `json:"email"`
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`)

// Validate checks the fields a Profile needs before it can be saved.
func (p Profile) Validate() error {
	switch {
	case !nameRe.MatchString(p.Name):
		return errors.New("name: use letters, digits, . _ - (no spaces, max 40)")
	case p.Provider != GitHub && p.Provider != GitLab:
		return errors.New("provider must be github or gitlab")
	case strings.TrimSpace(p.Host) == "" || strings.ContainsAny(p.Host, "/ \t"):
		return errors.New("host: a bare hostname like gitlab.com")
	case strings.TrimSpace(p.Username) == "":
		return errors.New("username is required")
	case strings.TrimSpace(p.CommitName) == "":
		return errors.New("commit name is required")
	case !strings.Contains(p.Email, "@"):
		return errors.New("commit email looks wrong")
	}
	return nil
}

func Dir() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "sticky")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "sticky")
}

func profilesPath() string { return filepath.Join(Dir(), "profiles.json") }
func activePath() string   { return filepath.Join(Dir(), "active") }

// Load returns every Profile, sorted by name.
func Load() ([]Profile, error) {
	b, err := os.ReadFile(profilesPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ps []Profile
	if err := json.Unmarshal(b, &ps); err != nil {
		return nil, fmt.Errorf("%s is corrupt: %w", profilesPath(), err)
	}
	sort.Slice(ps, func(i, j int) bool { return strings.ToLower(ps[i].Name) < strings.ToLower(ps[j].Name) })
	return ps, nil
}

func save(ps []Profile) error {
	if err := os.MkdirAll(Dir(), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(ps, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(profilesPath(), append(b, '\n'))
}

func writeAtomic(path string, b []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func Find(ps []Profile, name string) (Profile, bool) {
	for _, p := range ps {
		if strings.EqualFold(p.Name, name) {
			return p, true
		}
	}
	return Profile{}, false
}

// Add saves a new Profile and its token. It fails if the name is taken.
func Add(p Profile, token string) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(token) == "" {
		return errors.New("token is required")
	}
	ps, err := Load()
	if err != nil {
		return err
	}
	if _, ok := Find(ps, p.Name); ok {
		return fmt.Errorf("a profile named %q already exists", p.Name)
	}
	if err := keyring.Set(keychainService, p.Name, strings.TrimSpace(token)); err != nil {
		return fmt.Errorf("saving token to Keychain: %w", err)
	}
	return save(append(ps, p))
}

// Update replaces the Profile named oldName with p. An empty token keeps the
// saved one. Renaming moves the Keychain token and, if p is the Active
// Profile, the active file with it.
func Update(oldName string, p Profile, token string) error {
	if err := p.Validate(); err != nil {
		return err
	}
	ps, err := Load()
	if err != nil {
		return err
	}
	idx := -1
	for i, q := range ps {
		if strings.EqualFold(q.Name, oldName) {
			idx, oldName = i, q.Name
		}
	}
	if idx < 0 {
		return fmt.Errorf("no profile named %q", oldName)
	}
	for i, q := range ps {
		if i != idx && strings.EqualFold(q.Name, p.Name) {
			return fmt.Errorf("a profile named %q already exists", p.Name)
		}
	}
	token = strings.TrimSpace(token)
	renamed := p.Name != oldName
	if renamed {
		old, err := keyring.Get(keychainService, oldName)
		if err != nil && !errors.Is(err, keyring.ErrNotFound) {
			return fmt.Errorf("reading Keychain token: %w", err)
		}
		if token == "" {
			token = old
		}
		if token == "" {
			return errors.New("no saved token to carry over — enter one")
		}
		// Delete before Set so a case-only rename works whether or not the
		// Keychain treats account names case-sensitively.
		if err := keyring.Delete(keychainService, oldName); err != nil && !errors.Is(err, keyring.ErrNotFound) {
			return fmt.Errorf("moving Keychain token: %w", err)
		}
		if err := keyring.Set(keychainService, p.Name, token); err != nil {
			if old != "" {
				_ = keyring.Set(keychainService, oldName, old)
			}
			return fmt.Errorf("saving token to Keychain: %w", err)
		}
	} else if token != "" {
		if err := keyring.Set(keychainService, p.Name, token); err != nil {
			return fmt.Errorf("saving token to Keychain: %w", err)
		}
	}
	ps[idx] = p
	if err := save(ps); err != nil {
		return err
	}
	if a, _ := ActiveName(); strings.EqualFold(a, oldName) {
		return SetActive(p)
	}
	return nil
}

// Delete removes a Profile and its Keychain token. Deleting the Active
// Profile leaves no Active Profile.
func Delete(name string) error {
	ps, err := Load()
	if err != nil {
		return err
	}
	out := ps[:0]
	found := false
	for _, p := range ps {
		if strings.EqualFold(p.Name, name) {
			found = true
			name = p.Name
			continue
		}
		out = append(out, p)
	}
	if !found {
		return fmt.Errorf("no profile named %q", name)
	}
	if err := save(out); err != nil {
		return err
	}
	if err := keyring.Delete(keychainService, name); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("profile removed, but deleting its Keychain token failed: %w", err)
	}
	if a, _ := ActiveName(); strings.EqualFold(a, name) {
		if err := os.Remove(activePath()); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func Token(name string) (string, error) {
	return keyring.Get(keychainService, name)
}

// ActiveName returns the Active Profile's name, or "" if none is set.
func ActiveName() (string, error) {
	b, err := os.ReadFile(activePath())
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(strings.SplitN(string(b), "\n", 2)[0]), nil
}

// Active returns the Active Profile, if one is set and still exists.
func Active() (Profile, bool, error) {
	name, err := ActiveName()
	if err != nil || name == "" {
		return Profile{}, false, err
	}
	ps, err := Load()
	if err != nil {
		return Profile{}, false, err
	}
	p, ok := Find(ps, name)
	return p, ok, nil
}

// SetActive records p as the Active Profile.
func SetActive(p Profile) error {
	if err := os.MkdirAll(Dir(), 0o700); err != nil {
		return err
	}
	return writeAtomic(activePath(), []byte(p.Name+"\n"+string(p.Provider)+"\n"))
}
