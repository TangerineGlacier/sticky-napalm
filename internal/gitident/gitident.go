// Package gitident performs a Switch and speaks git's credential-helper protocol.
package gitident

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/TangerineGlacier/sticky-napalm/internal/store"
)

func gitGlobal(args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"config", "--global"}, args...)...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// GlobalIdentity returns the current global user.name and user.email.
func GlobalIdentity() (name, email string) {
	name, _ = gitGlobal("--get", "user.name")
	email, _ = gitGlobal("--get", "user.email")
	return
}

// Switch makes p the Active Profile: global commit identity + active file.
func Switch(p store.Profile) error {
	if out, err := gitGlobal("user.name", p.CommitName); err != nil {
		return fmt.Errorf("git config user.name: %v: %s", err, out)
	}
	if out, err := gitGlobal("user.email", p.Email); err != nil {
		return fmt.Errorf("git config user.email: %v: %s", err, out)
	}
	return store.SetActive(p)
}

// Credential implements `git credential-<helper> <op>`. Only "get" answers;
// it returns the Active Profile's token when the requested host is that
// Profile's host, and stays silent otherwise so git reports an auth failure.
func Credential(op string, in io.Reader, out io.Writer) error {
	if op != "get" {
		_, _ = io.Copy(io.Discard, in)
		return nil
	}
	req := map[string]string{}
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			break
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			req[k] = v
		}
	}
	if req["protocol"] != "https" {
		return nil
	}
	p, ok, err := store.Active()
	if err != nil || !ok {
		return err
	}
	if !strings.EqualFold(req["host"], p.Host) {
		return nil
	}
	tok, err := store.Token(p.Name)
	if err != nil {
		return fmt.Errorf("sticky: no Keychain token for profile %q: %w", p.Name, err)
	}
	_, err = fmt.Fprintf(out, "username=%s\npassword=%s\n", p.Username, tok)
	return err
}
