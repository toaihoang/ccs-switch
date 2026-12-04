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
	// Arg2 is a second argument, after Arg; msgNone when there is none. With
	// Arg2Rest it takes every remaining word, so a label needs no quotes.
	Arg2         msgKey
	Arg2Required bool
	Arg2Rest     bool
	// Passthrough leaves the arguments to the command, unchecked: they may
	// include those of another program after "--".
	Passthrough bool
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
		Name:    "ls",
		Aliases: []string{"list"},
		Arg:     msgArgLong,
		Group:   msgGroupAccounts,
		Short:   msgLsShort,
		Long:    msgLsLong,
		Examples: []example{
			{"toa ls", msgLsExShort},
			{"toa ls -l", msgLsExLong},
			{"toa ls --json", msgLsExJSON},
		},
	},
	{
		Name:        "run",
		Arg:         msgArgName,
		Arg2:        msgArgRunCommand,
		Passthrough: true,
		Group:       msgGroupAccounts,
		Short:       msgRunShort,
		Long:        msgRunLong,
		Examples: []example{
			{"toa run work", msgRunExName},
			{"toa run work -- claude --resume", msgRunExCommand},
			{"toa run", msgRunExProject},
		},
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
		Name:        "label",
		Aliases:     []string{"tag"},
		Arg:         msgArgName,
		ArgRequired: true,
		Arg2:        msgArgLabel,
		Arg2Rest:    true,
		Group:       msgGroupAccounts,
		Short:       msgLabelShort,
		Long:        msgLabelLong,
		Examples: []example{
			{"toa label dev R1 Concepts - Work", msgLabelExSet},
			{"toa label dev", msgLabelExShow},
			{"toa label dev --clear", msgLabelExClear},
		},
	},
	{
		Name:         "rename",
		Aliases:      []string{"mv"},
		Arg:          msgArgName,
		ArgRequired:  true,
		Arg2:         msgArgNewName,
		Arg2Required: true,
		Group:        msgGroupAccounts,
		Short:        msgRenameShort,
		Long:         msgRenameLong,
		Examples:     []example{{"toa rename dev@r1concepts.com work", msgNone}},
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
		Name:  "schedule",
		Arg:   msgArgOnOff,
		Group: msgGroupSetup,
		Short: msgScheduleShort,
		Long:  msgScheduleLong,
		Examples: []example{
			{"toa schedule on", msgScheduleExOn},
			{"toa schedule off", msgScheduleExOff},
			{"toa schedule", msgScheduleExShow},
		},
	},
	{
		Name:  "tray",
		Arg:   msgArgOnOff,
		Group: msgGroupSetup,
		Short: msgTrayShort,
		Long:  msgTrayLong,
		Examples: []example{
			{"toa tray on", msgTrayExOn},
			{"toa tray off", msgTrayExOff},
			{"toa tray", msgTrayExShow},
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
		Name:        "completion",
		Arg:         msgArgShell,
		ArgRequired: true,
		Group:       msgGroupOther,
		Short:       msgCompletionShort,
		Long:        msgCompletionLong,
		Examples: []example{
			{"toa completion powershell | Out-String | Invoke-Expression", msgCompletionExPowerShell},
			{`eval "$(toa completion bash)"`, msgCompletionExBash},
			{"source <(toa completion zsh)", msgCompletionExZsh},
		},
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

// argLabel returns, for example, "<name>", "[email]" or "<name> [label]" in
// the app's language.
func (a *App) argLabel(c *command) string {
	label := func(key msgKey, required bool) string {
		if key == msgNone {
			return ""
		}
		if required {
			return "<" + a.t(key) + ">"
		}
		return "[" + a.t(key) + "]"
	}
	return strings.TrimSpace(label(c.Arg, c.ArgRequired) + " " + label(c.Arg2, c.Arg2Required))
}

func (a *App) usageLine(c *command) string {
	return strings.TrimSpace("toa " + c.Name + " " + a.argLabel(c))
}

// checkArgs returns the arguments of c, at most two: with Arg2Rest the words
// after the first are joined into the second.
func (a *App) checkArgs(c *command, rest []string) ([]string, error) {
	if c.Passthrough {
		return rest, nil
	}
	minArgs, maxArgs := 0, 0
	if c.Arg != msgNone {
		maxArgs = 1
		if c.ArgRequired {
			minArgs = 1
		}
	}
	if c.Arg2 != msgNone {
		maxArgs = 2
		if c.Arg2Required {
			minArgs = 2
		}
		if c.Arg2Rest {
			maxArgs = len(rest) + 2
		}
	}

	if len(rest) < minArgs || len(rest) > maxArgs {
		return nil, errors.New(a.t(msgErrWrongArgs, a.usageLine(c), c.Name))
	}
	if c.Arg2Rest && len(rest) > 2 {
		rest = []string{rest[0], strings.Join(rest[1:], " ")}
	}
	return rest, nil
}
