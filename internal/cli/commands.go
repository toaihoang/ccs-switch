package cli

import (
	"fmt"
	"slices"
	"strings"
)

const (
	groupAccounts = "ACCOUNT COMMANDS"
	groupAuth     = "AUTHENTICATION COMMANDS"
	groupSetup    = "SETUP COMMANDS"
	groupOther    = "OTHER COMMANDS"
)

var groups = []string{groupAccounts, groupAuth, groupSetup, groupOther}

type example struct {
	Line    string
	Comment string
}

type command struct {
	Name     string
	Aliases  []string
	Args     string // "" none, "[x]" optional, "<x>" required; checkArgs relies on this.
	Group    string
	Short    string
	Long     string
	Examples []example
}

var commands = []command{
	{
		Name:  "use",
		Args:  "<name>",
		Group: groupAccounts,
		Short: "Switch to a saved account",
		Long: "Saves the current account's latest tokens to its profile, then makes Claude Code use profile <name>.\n" +
			"You can also run 'ccs <name>', and a unique prefix of the name is enough (case-insensitive).\n" +
			"After switching, start a new Claude Code session or run 'Developer: Reload Window' in VS Code.",
		Examples: []example{
			{"ccs use alice@example.com", "Full name"},
			{"ccs alice", "Short form with a prefix"},
		},
	},
	{
		Name:     "ls",
		Aliases:  []string{"list"},
		Group:    groupAccounts,
		Short:    "List saved accounts",
		Long:     "Shows a table of saved accounts with profile name, email, plan and login expiration date. * marks the active account.",
		Examples: []example{{"ccs ls", ""}},
	},
	{
		Name:     "current",
		Aliases:  []string{"whoami"},
		Group:    groupAccounts,
		Short:    "Show the active account",
		Long:     "Prints the profile name, email and plan of the account Claude Code is logged in with.",
		Examples: []example{{"ccs current", ""}},
	},
	{
		Name:    "add",
		Aliases: []string{"save"},
		Args:    "[name]",
		Group:   groupAccounts,
		Short:   "Save the logged-in account as a profile",
		Long:    "Saves the account Claude Code is logged in with. Without [name], the email is used as the profile name.",
		Examples: []example{
			{"ccs add", "Profile name = email"},
			{"ccs add work", "Custom profile name"},
		},
	},
	{
		Name:     "rm",
		Aliases:  []string{"remove"},
		Args:     "<name>",
		Group:    groupAccounts,
		Short:    "Delete a saved account",
		Long:     "Deletes a saved profile after confirmation. The account Claude Code is logged in with is not affected.",
		Examples: []example{{"ccs rm bob", ""}},
	},
	{
		Name:  "login",
		Args:  "[email]",
		Group: groupAuth,
		Short: "Log in to a new account and save it",
		Long: "Saves the current account, runs 'claude auth login' (opens the browser with [email] pre-filled), then saves the new account as a profile named after its email.\n" +
			"Check the account in the browser before you click Authorize. If claude.ai is signed in to another account, open the link in a private window.",
		Examples: []example{{"ccs login bob@example.com", ""}},
	},
	{
		Name:  "logout",
		Group: groupAuth,
		Short: "Log out of the active account and delete its profile",
		Long: "Runs 'claude auth logout', then deletes the account's profile, because logging out may revoke the saved tokens.\n" +
			"You do not need it to switch accounts; use 'ccs <name>' or 'ccs login' instead.",
		Examples: []example{{"ccs logout", ""}},
	},
	{
		Name:  "install",
		Group: groupSetup,
		Short: "Install ccs for the current user",
		Long: "Copies ccs to a per-user folder (%LOCALAPPDATA%\\Programs\\ccs on Windows, ~/.local/bin on Linux) and adds it to your PATH. No administrator rights are needed.\n" +
			"Double-clicking ccs.exe does the same. Run it again to update an installed copy.",
		Examples: []example{{"ccs install", ""}},
	},
	{
		Name:  "uninstall",
		Group: groupSetup,
		Short: "Remove ccs from this computer",
		Long: "Removes ccs from your PATH and deletes the installed copy. Saved accounts in ~/.claude-switch are kept;\n" +
			"delete that folder to remove them as well.",
		Examples: []example{{"ccs uninstall", ""}},
	},
	{
		Name:     "help",
		Args:     "[command]",
		Group:    groupOther,
		Short:    "Show help for ccs or for a command",
		Long:     "Without [command], shows the general help. With [command], shows that command's help (same as 'ccs <command> --help').",
		Examples: []example{{"ccs help login", ""}},
	},
	{
		Name:     "version",
		Group:    groupOther,
		Short:    "Show the version",
		Long:     "Prints the ccs version.",
		Examples: []example{{"ccs version", ""}},
	},
}

func findCommand(name string) (*command, bool) {
	for i := range commands {
		c := &commands[i]
		if c.Name == name || slices.Contains(c.Aliases, name) {
			return c, true
		}
	}
	return nil, false
}

func isCommandName(name string) bool {
	_, ok := findCommand(name)
	return ok
}

func (c *command) usageLine() string {
	return strings.TrimSpace("ccs " + c.Name + " " + c.Args)
}

func (c *command) checkArgs(rest []string) (string, error) {
	minArgs, maxArgs := 0, 0
	switch {
	case strings.HasPrefix(c.Args, "<"):
		minArgs, maxArgs = 1, 1
	case strings.HasPrefix(c.Args, "["):
		maxArgs = 1
	}

	if len(rest) < minArgs || len(rest) > maxArgs {
		return "", fmt.Errorf("wrong number of arguments; usage: %s (see 'ccs %s --help')", c.usageLine(), c.Name)
	}
	if len(rest) == 1 {
		return rest[0], nil
	}
	return "", nil
}
