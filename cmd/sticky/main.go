// sticky switches the git Profile this machine commits and pushes as.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/TangerineGlacier/sticky-napalm/internal/gitident"
	"github.com/TangerineGlacier/sticky-napalm/internal/setup"
	"github.com/TangerineGlacier/sticky-napalm/internal/store"
	"github.com/TangerineGlacier/sticky-napalm/internal/tui"
	"github.com/TangerineGlacier/sticky-napalm/internal/verify"
)

const usage = `sticky — git profile switcher

  sticky                 open the Picker (switch, add, edit, delete)
  sticky <name>          switch to a Profile directly
  sticky edit <name>     edit a Profile (blank token keeps the saved one)
  sticky current         print the Active Profile
  sticky list            list Profiles
  sticky import-gh [name] add your current gh login as a Profile
  sticky init            wire sticky into git, zsh and Powerlevel10k (backs up first)

internal:
  sticky credential <get|store|erase>   git credential helper
  sticky pick            Picker; exits 0 only if a Switch happened
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "sticky:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		_, err := tui.Run()
		return err
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Print(usage)
	case "pick":
		switched, err := tui.Run()
		if err != nil {
			return err
		}
		if !switched {
			os.Exit(1)
		}
	case "credential":
		if len(args) < 2 {
			return fmt.Errorf("usage: sticky credential <get|store|erase>")
		}
		return gitident.Credential(args[1], os.Stdin, os.Stdout)
	case "current":
		name, err := store.ActiveName()
		if err != nil {
			return err
		}
		if name == "" {
			os.Exit(1)
		}
		fmt.Println(name)
	case "list", "ls":
		ps, err := store.Load()
		if err != nil {
			return err
		}
		active, _ := store.ActiveName()
		for _, p := range ps {
			mark := " "
			if strings.EqualFold(p.Name, active) {
				mark = "*"
			}
			fmt.Printf("%s %-20s %-7s %s@%s\n", mark, p.Name, p.Provider, p.Username, p.Host)
		}
	case "edit":
		if len(args) != 2 {
			return fmt.Errorf("usage: sticky edit <name>")
		}
		return tui.RunEdit(args[1])
	case "init":
		return setup.Init(os.Stdout)
	case "import-gh":
		name := ""
		if len(args) > 1 {
			name = args[1]
		}
		return importGh(name)
	default:
		if len(args) > 1 {
			return fmt.Errorf("unknown command %q\n\n%s", strings.Join(args, " "), usage)
		}
		ps, err := store.Load()
		if err != nil {
			return err
		}
		p, ok := store.Find(ps, args[0])
		if !ok {
			return fmt.Errorf("no profile named %q (run `sticky` to add one)", args[0])
		}
		if err := gitident.Switch(p); err != nil {
			return err
		}
		fmt.Println("sticky: now using " + p.Name)
	}
	return nil
}

// importGh turns the current gh login into a Profile and, if nothing is
// active yet, makes it the Active Profile.
func importGh(name string) error {
	login, err := exec.Command("gh", "api", "user", "--jq", ".login").Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("gh api user failed (is gh logged in?): %s", strings.TrimSpace(string(ee.Stderr)))
		}
		return fmt.Errorf("running gh: %w", err)
	}
	tok, err := exec.Command("gh", "auth", "token").Output()
	if err != nil {
		return fmt.Errorf("gh auth token: %w", err)
	}
	commitName, email := gitident.GlobalIdentity()
	p := store.Profile{
		Name: strings.TrimSpace(string(login)), Provider: store.GitHub, Host: "github.com",
		Username: strings.TrimSpace(string(login)), CommitName: commitName, Email: email,
	}
	if name != "" {
		p.Name = name
	}
	token := strings.TrimSpace(string(tok))
	if err := p.Validate(); err != nil {
		return err
	}
	if err := verify.Token(p, token); err != nil {
		return err
	}
	if err := store.Add(p, token); err != nil {
		return err
	}
	fmt.Printf("added %s (%s <%s>)\n", p.Name, p.CommitName, p.Email)
	if a, _ := store.ActiveName(); a == "" {
		if err := gitident.Switch(p); err != nil {
			return err
		}
		fmt.Println("sticky: now using " + p.Name)
	}
	return nil
}
