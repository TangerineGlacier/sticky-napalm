package setup

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const p10kSample = `  typeset -g POWERLEVEL9K_LEFT_PROMPT_ELEMENTS=(
    os_icon                 # os identifier
  )

  typeset -g POWERLEVEL9K_RIGHT_PROMPT_ELEMENTS=(
    status                  # exit code of the last command
    direnv                  # direnv status (https://direnv.net/)
    virtualenv              # python virtual environment (https://docs.python.org/3/library/venv.html)
    anaconda                # conda environment (https://conda.io/)
  )
`

func TestInitIsIdempotent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	gitconfig := "[user]\n\tname = X\n[credential]\n\thelper = store\n[credential \"https://github.com\"]\n\thelper = \n\thelper = !/opt/homebrew/bin/gh auth git-credential\n"
	os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(gitconfig), 0o644)
	os.WriteFile(filepath.Join(home, ".zshrc"), []byte("source foo\n"), 0o644)
	os.WriteFile(filepath.Join(home, ".p10k.zsh"), []byte(p10kSample), 0o644)

	for i := 0; i < 2; i++ {
		if err := Init(io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	out, _ := exec.Command("git", "config", "--global", "--get-regexp", "credential").Output()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 2 || lines[0] != "credential.helper " || !strings.HasSuffix(lines[1], "' credential") {
		t.Fatalf("unexpected credential config:\n%s", out)
	}
	if n, _ := exec.Command("git", "config", "--global", "user.name").Output(); strings.TrimSpace(string(n)) != "X" {
		t.Fatal("user.name must survive")
	}
	zshrc, _ := os.ReadFile(filepath.Join(home, ".zshrc"))
	if strings.Count(string(zshrc), "sticky/sticky.zsh") != 2 { // one source line mentions the path twice
		t.Fatalf("zshrc:\n%s", zshrc)
	}
	p10k, _ := os.ReadFile(filepath.Join(home, ".p10k.zsh"))
	s := string(p10k)
	if strings.Count(s, "    sticky ") != 1 || strings.Index(s, "    sticky ") > strings.Index(s, "virtualenv") || strings.Index(s, "    sticky ") < strings.Index(s, "direnv") {
		t.Fatalf("p10k:\n%s", s)
	}
	backups, _ := os.ReadDir(filepath.Join(home, ".config", "sticky", "backup"))
	if len(backups) == 0 {
		t.Fatal("no backup made")
	}
}
