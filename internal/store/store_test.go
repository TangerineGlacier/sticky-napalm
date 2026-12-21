package store

import (
	"testing"

	"github.com/zalando/go-keyring"
)

func setup(t *testing.T) {
	keyring.MockInit()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

var work = Profile{Name: "Work", Provider: GitHub, Host: "github.com", Username: "u", CommitName: "Me", Email: "me@x.io"}

func TestUpdateKeepsTokenWhenBlank(t *testing.T) {
	setup(t)
	if err := Add(work, "tok1"); err != nil {
		t.Fatal(err)
	}
	p := work
	p.Email = "new@x.io"
	if err := Update("work", p, ""); err != nil {
		t.Fatal(err)
	}
	ps, _ := Load()
	if len(ps) != 1 || ps[0].Email != "new@x.io" {
		t.Fatalf("got %+v", ps)
	}
	if tok, _ := Token("Work"); tok != "tok1" {
		t.Fatalf("token %q", tok)
	}
	if err := Update("Work", p, " tok2 "); err != nil {
		t.Fatal(err)
	}
	if tok, _ := Token("Work"); tok != "tok2" {
		t.Fatalf("token %q", tok)
	}
}

func TestUpdateRenameMovesTokenAndActive(t *testing.T) {
	setup(t)
	if err := Add(work, "tok"); err != nil {
		t.Fatal(err)
	}
	if err := SetActive(work); err != nil {
		t.Fatal(err)
	}
	p := work
	p.Name = "Job"
	if err := Update("Work", p, ""); err != nil {
		t.Fatal(err)
	}
	if tok, err := Token("Job"); err != nil || tok != "tok" {
		t.Fatalf("new token %q %v", tok, err)
	}
	if _, err := Token("Work"); err == nil {
		t.Fatal("old Keychain entry should be gone")
	}
	if a, _ := ActiveName(); a != "Job" {
		t.Fatalf("active %q", a)
	}

	// case-only rename
	p.Name = "JOB"
	if err := Update("Job", p, ""); err != nil {
		t.Fatal(err)
	}
	if tok, _ := Token("JOB"); tok != "tok" {
		t.Fatalf("case rename token %q", tok)
	}
}

func TestUpdateRejectsTakenNameAndUnknown(t *testing.T) {
	setup(t)
	other := work
	other.Name = "Home"
	for _, p := range []Profile{work, other} {
		if err := Add(p, "t"); err != nil {
			t.Fatal(err)
		}
	}
	p := work
	p.Name = "home"
	if err := Update("Work", p, ""); err == nil {
		t.Fatal("rename onto existing name should fail")
	}
	if err := Update("Nope", work, "t"); err == nil {
		t.Fatal("unknown profile should fail")
	}
}
