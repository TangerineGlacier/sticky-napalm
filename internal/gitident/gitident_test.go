package gitident

import (
	"bytes"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/TangerineGlacier/sticky-napalm/internal/store"
)

func setup(t *testing.T) {
	t.Helper()
	keyring.MockInit()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	gh := store.Profile{Name: "Personal", Provider: store.GitHub, Host: "github.com", Username: "me", CommitName: "Me", Email: "me@x.io"}
	gl := store.Profile{Name: "Work", Provider: store.GitLab, Host: "gitlab.corp.io", Username: "me-work", CommitName: "Me W", Email: "me@corp.io"}
	if err := store.Add(gh, "ghtok"); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(gl, "gltok"); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, host string) string {
	var out bytes.Buffer
	if err := Credential("get", strings.NewReader("protocol=https\nhost="+host+"\npath=a/b.git\n\n"), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestCredentialAnswersOnlyForActiveHost(t *testing.T) {
	setup(t)
	if got := get(t, "github.com"); got != "" {
		t.Fatalf("no active profile should answer nothing, got %q", got)
	}
	ps, _ := store.Load()
	work, _ := store.Find(ps, "work")
	if err := Switch(work); err != nil {
		t.Fatal(err)
	}
	if got := get(t, "gitlab.corp.io"); got != "username=me-work\npassword=gltok\n" {
		t.Fatalf("got %q", got)
	}
	if got := get(t, "github.com"); got != "" {
		t.Fatalf("other host must stay silent, got %q", got)
	}
	if n, e := GlobalIdentity(); n != "Me W" || e != "me@corp.io" {
		t.Fatalf("identity not switched: %q %q", n, e)
	}
}

func TestDeleteActiveClearsActive(t *testing.T) {
	setup(t)
	ps, _ := store.Load()
	p, _ := store.Find(ps, "Personal")
	_ = Switch(p)
	if err := store.Delete("personal"); err != nil {
		t.Fatal(err)
	}
	if a, _ := store.ActiveName(); a != "" {
		t.Fatalf("active should be cleared, got %q", a)
	}
	if _, err := store.Token("Personal"); err == nil {
		t.Fatal("token should be gone")
	}
	if err := store.Add(store.Profile{Name: "WORK", Provider: store.GitHub, Host: "github.com", Username: "u", CommitName: "n", Email: "a@b"}, "t"); err == nil {
		t.Fatal("duplicate name (case-insensitive) must be rejected")
	}
}
