package cli

import (
	"errors"
	"slices"
	"strings"
)

var groups = []msgKey{msgGroupAccounts, msgGroupAuth, msgGroupSetup, msgGroupOther}

type example struct {
	Line    string
	Comment msgKey
}

type command struct {
	Name        string
	Aliases     []string
	Arg         msgKey // Placeholder shown in usage; msgNone when the command takes no argument.
	ArgRequired bool
	Group       msgKey
	Short       msgKey
	Long        msgKey
	Examples    []example
}

var commands = []command{
	{
		Name:        "use",
		Arg:         msgArgName,
		ArgRequired: true,
		Group:       msgGroupAccounts,
		Short:       msgUseShort,
		Long:        msgUseLong,
		Examples: []example{
			{"toa use alice@example.com", msgUseExFull},
			{"toa alice", msgUseExPrefix},
		},
	},
	{
		Name:     "ls",
		Aliases:  []string{"list"},
		Group:    msgGroupAccounts,
		Short:    msgLsShort,
		Long:     msgLsLong,
		Examples: []example{{"toa ls", msgNone}},
	},
	{
		Name:    "refresh",
		Aliases: []string{"renew"},
		Arg:     msgArgName,
		Group:   msgGroupAccounts,
		Short:   msgRefreshShort,
		Long:    msgRefreshLong,
		Examples: []example{
			{"toa refresh", msgRefreshExAll},
			{"toa refresh bob", msgRefreshExOne},
		},
	},
	{
		Name:     "current",
		Aliases:  []string{"whoami"},
		Group:    msgGroupAccounts,
		Short:    msgCurrentShort,
		Long:     msgCurrentLong,
		Examples: []example{{"toa current", msgNone}},
	},
	{
		Name:    "add",
		Aliases: []string{"save"},
		Arg:     msgArgName,
		Group:   msgGroupAccounts,
		Short:   msgAddShort,
		Long:    msgAddLong,
		Examples: []example{
			{"toa add", msgAddExEmail},
			{"toa add work", msgAddExCustom},
		},
	},
	{
		Name:        "rm",
		Aliases:     []string{"remove"},
		Arg:         msgArgName,
		ArgRequired: true,
		Group:       msgGroupAccounts,
		Short:       msgRmShort,
		Long:        msgRmLong,
		Examples:    []example{{"toa rm bob", msgNone}},
	},
	{
		Name:     "login",
		Arg:      msgArgEmail,
		Group:    msgGroupAuth,
		Short:    msgLoginShort,
		Long:     msgLoginLong,
		Examples: []example{{"toa login bob@example.com", msgNone}},
	},
	{
		Name:     "logout",
		Group:    msgGroupAuth,
		Short:    msgLogoutShort,
		Long:     msgLogoutLong,
		Examples: []example{{"toa logout", msgNone}},
	},
	{
		Name:     "install",
		Group:    msgGroupSetup,
		Short:    msgInstallShort,
		Long:     msgInstallLong,
		Examples: []example{{"toa install", msgNone}},
	},
	{
		Name:     "update",
		Aliases:  []string{"upgrade"},
		Group:    msgGroupSetup,
		Short:    msgUpdateShort,
		Long:     msgUpdateLong,
		Examples: []example{{"toa update", msgNone}},
	},
	{
		Name:  "statusline",
		Arg:   msgArgOnOff,
		Group: msgGroupSetup,
		Short: msgStatusLineShort,
		Long:  msgStatusLineLong,
		Examples: []example{
			{"toa statusline on", msgStatusLineExOn},
			{"toa statusline off", msgStatusLineExOff},
			{"toa statusline", msgStatusLineExShow},
		},
	},
	{
		Name:     "doctor",
		Group:    msgGroupSetup,
		Short:    msgDoctorShort,
		Long:     msgDoctorLong,
		Examples: []example{{"toa doctor", msgNone}},
	},
	{
		Name:     "uninstall",
		Group:    msgGroupSetup,
		Short:    msgUninstallShort,
		Long:     msgUninstallLong,
		Examples: []example{{"toa uninstall", msgNone}},
	},
	{
		Name:    "lang",
		Aliases: []string{"language"},
		Arg:     msgArgLanguage,
		Group:   msgGroupSetup,
		Short:   msgLangShort,
		Long:    msgLangLong,
		Examples: []example{
			{"toa lang", msgLangExShow},
			{"toa lang vi", msgLangExVi},
			{"toa lang en", msgLangExEn},
			{"toa lang auto", msgLangExAuto},
		},
	},
	{
		Name:     "help",
		Arg:      msgArgCommand,
		Group:    msgGroupOther,
		Short:    msgHelpShort,
		Long:     msgHelpLong,
		Examples: []example{{"toa help login", msgNone}},
	},
	{
		Name:     "version",
		Group:    msgGroupOther,
		Short:    msgVersionShort,
		Long:     msgVersionLong,
		Examples: []example{{"toa version", msgNone}},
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

// argLabel returns, for example, "<name>" or "[email]" in the app's language.
func (a *App) argLabel(c *command) string {
	if c.Arg == msgNone {
		return ""
	}
	if c.ArgRequired {
		return "<" + a.t(c.Arg) + ">"
	}
	return "[" + a.t(c.Arg) + "]"
}

func (a *App) usageLine(c *command) string {
	return strings.TrimSpace("toa " + c.Name + " " + a.argLabel(c))
}

func (a *App) checkArgs(c *command, rest []string) (string, error) {
	minArgs, maxArgs := 0, 0
	switch {
	case c.ArgRequired:
		minArgs, maxArgs = 1, 1
	case c.Arg != msgNone:
		maxArgs = 1
	}

	if len(rest) < minArgs || len(rest) > maxArgs {
		return "", errors.New(a.t(msgErrWrongArgs, a.usageLine(c), c.Name))
	}
	if len(rest) == 1 {
		return rest[0], nil
	}
	return "", nil
}
