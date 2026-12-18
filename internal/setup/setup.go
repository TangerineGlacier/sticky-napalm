// Package setup wires sticky into git, zsh and Powerlevel10k, backing up
// every file it touches first. It is idempotent.
package setup

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/TangerineGlacier/sticky-napalm/internal/store"
)

//go:embed sticky.zsh
var zshIntegration string

const p10kLine = "sticky                  # active git profile (sticky-napalm)"

// Init performs the whole install and returns a log of what it did.
func Init(w io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}

	gitconfig := filepath.Join(home, ".gitconfig")
	zshrc := filepath.Join(home, ".zshrc")
	p10k := filepath.Join(home, ".p10k.zsh")

	backup := filepath.Join(store.Dir(), "backup", time.Now().Format("20060102-150405.000000"))
	if err := os.MkdirAll(backup, 0o700); err != nil {
		return err
	}
	for _, f := range []string{gitconfig, zshrc, p10k} {
		if err := copyIfExists(f, filepath.Join(backup, filepath.Base(f))); err != nil {
			return fmt.Errorf("backing up %s: %w", f, err)
		}
	}
	fmt.Fprintf(w, "backed up ~/.gitconfig ~/.zshrc ~/.p10k.zsh → %s\n", backup)

	if err := configureGit(exe); err != nil {
		return err
	}
	fmt.Fprintf(w, "git: credential helper is now sticky (%s)\n", exe)

	zshFile := filepath.Join(store.Dir(), "sticky.zsh")
	if err := os.WriteFile(zshFile, []byte(zshIntegration), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(w, "wrote %s\n", zshFile)

	added, err := ensureZshrc(zshrc, zshFile)
	if err != nil {
		return err
	}
	if added {
		fmt.Fprintln(w, "~/.zshrc: added source line")
	} else {
		fmt.Fprintln(w, "~/.zshrc: already sources sticky")
	}

	msg, err := ensureP10k(p10k)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "~/.p10k.zsh: "+msg)
	fmt.Fprintln(w, "\nOpen a new terminal (or `exec zsh`) to load it.")
	return nil
}

func copyIfExists(src, dst string) error {
	b, err := os.ReadFile(src)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o600)
}

func git(args ...string) (string, int) {
	cmd := exec.Command("git", append([]string{"config", "--global"}, args...)...)
	out, err := cmd.CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		code = -1
	}
	return strings.TrimSpace(string(out)), code
}

// configureGit replaces every global credential helper with sticky. The empty
// helper first resets helpers inherited from system config (e.g. osxkeychain),
// so nothing but the Active Profile ever answers.
func configureGit(exe string) error {
	if out, code := git("--unset-all", "credential.helper"); code != 0 && code != 5 {
		return fmt.Errorf("git config --unset-all credential.helper: %s", out)
	}
	sections, _ := git("--get-regexp", `^credential\..+\.helper$`)
	seen := map[string]bool{}
	for _, line := range strings.Split(sections, "\n") {
		key, _, _ := strings.Cut(line, " ")
		if key == "" {
			continue
		}
		sec := strings.TrimSuffix(key, ".helper")
		if !seen[sec] {
			seen[sec] = true
			if out, code := git("--unset-all", key); code != 0 && code != 5 {
				return fmt.Errorf("git config --unset-all %s: %s", key, out)
			}
			git("--remove-section", sec) // fails harmlessly if section still has other keys
		}
	}
	if out, code := git("--add", "credential.helper", ""); code != 0 {
		return fmt.Errorf("git config: %s", out)
	}
	helper := "!'" + strings.ReplaceAll(exe, "'", `'\''`) + "' credential"
	if out, code := git("--add", "credential.helper", helper); code != 0 {
		return fmt.Errorf("git config: %s", out)
	}
	return nil
}

func ensureZshrc(zshrc, zshFile string) (bool, error) {
	b, err := os.ReadFile(zshrc)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	if strings.Contains(string(b), "sticky/sticky.zsh") {
		return false, nil
	}
	f, err := os.OpenFile(zshrc, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "\n# sticky-napalm: git profile switcher\n[[ -r %q ]] && source %q\n", zshFile, zshFile)
	return true, err
}

var (
	rightStart = regexp.MustCompile(`^\s*typeset -g POWERLEVEL9K_RIGHT_PROMPT_ELEMENTS=\(`)
	hasSticky  = regexp.MustCompile(`(?m)^\s*sticky\s`)
	venvLine   = regexp.MustCompile(`^(\s*)virtualenv\b`)
	itemLine   = regexp.MustCompile(`^(\s*)[a-z_0-9]+\b`)
)

// ensureP10k puts the sticky segment just before virtualenv in the right prompt.
func ensureP10k(path string) (string, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "not found — add `sticky` to POWERLEVEL9K_RIGHT_PROMPT_ELEMENTS yourself", nil
	}
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(b), "\n")
	start := -1
	for i, l := range lines {
		if rightStart.MatchString(l) {
			start = i
			break
		}
	}
	if start < 0 {
		return "no RIGHT_PROMPT_ELEMENTS found — add `sticky` yourself", nil
	}
	end := start
	for end < len(lines) && strings.TrimSpace(lines[end]) != ")" {
		end++
	}
	block := strings.Join(lines[start:min(end+1, len(lines))], "\n")
	if hasSticky.MatchString(block) {
		return "segment already present", nil
	}
	at, indent := -1, "    "
	for i := start + 1; i < end; i++ {
		if m := venvLine.FindStringSubmatch(lines[i]); m != nil {
			at, indent = i, m[1]
			break
		}
		if m := itemLine.FindStringSubmatch(lines[i]); m != nil && at < 0 {
			indent = m[1]
		}
	}
	if at < 0 {
		at = start + 1
	}
	out := append([]string{}, lines[:at]...)
	out = append(out, indent+p10kLine)
	out = append(out, lines[at:]...)
	if err := os.WriteFile(path, []byte(strings.Join(out, "\n")), 0o644); err != nil {
		return "", err
	}
	return "added purple `sticky` segment before virtualenv", nil
}
