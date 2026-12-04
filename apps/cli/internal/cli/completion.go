package cli

import (
	"errors"
	"slices"
	"strings"
)

// completeArg is the hidden command the completion scripts run on each Tab:
// "toa __complete _<word being typed> <words before it...>". The word being
// typed comes first, behind "_", because Windows PowerShell drops empty
// arguments it passes to programs.
const completeArg = "__complete"

// The scripts 'toa completion <shell>' prints. Each asks toa for the
// candidates, so new profiles are offered at once.
var completionScripts = map[string]string{
	"powershell": `# toa: Tab completion for PowerShell.
Register-ArgumentCompleter -Native -CommandName 'toa', 'toa.exe' -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $words = @($commandAst.CommandElements | Select-Object -Skip 1 | ForEach-Object { $_.Extent.Text })
    if ($wordToComplete -ne '' -and $words.Count -gt 0) { $words = @($words | Select-Object -SkipLast 1) }
    & toa __complete "_$wordToComplete" @words 2>$null | ForEach-Object {
        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
}
`,
	"bash": `# toa: Tab completion for bash.
_toa() {
    local cur=${COMP_WORDS[COMP_CWORD]} IFS=$'\n'
    COMPREPLY=($(toa __complete "_$cur" "${COMP_WORDS[@]:1:COMP_CWORD-1}" 2>/dev/null))
}
complete -o default -F _toa toa
`,
	"zsh": `#compdef toa
# toa: Tab completion for zsh.
_toa() {
    local -a candidates
    candidates=(${(f)"$(toa __complete "_${words[CURRENT]}" "${(@)words[2,CURRENT-1]}" 2>/dev/null)"})
    compadd -a candidates
}
compdef _toa toa
`,
}

func (a *App) cmdCompletion(shell string) error {
	script, ok := completionScripts[strings.ToLower(shell)]
	if !ok {
		return errors.New(a.t(msgErrUnknownShell, shell))
	}
	a.writef("%s", script)
	return nil
}

// cmdComplete prints the candidates for the word being typed, one per line.
func (a *App) cmdComplete(args []string) error {
	if len(args) == 0 || !strings.HasPrefix(args[0], "_") {
		return nil
	}
	cur := strings.TrimPrefix(args[0], "_")
	for _, c := range a.completions(args[1:], cur) {
		a.writeln(c)
	}
	return nil
}

// completions lists what may follow the words before, starting with cur.
func (a *App) completions(before []string, cur string) []string {
	var all []string
	if len(before) == 0 {
		if strings.HasPrefix(cur, "-") {
			all = []string{"--help", "--version"}
		} else {
			all = append(a.commandNames(), a.profileNames()...) // 'toa <name>' switches.
		}
		return withPrefix(all, cur)
	}

	c, ok := findCommand(before[0])
	if !ok || slices.Contains(before, "--") {
		return nil // 'toa <name>' takes nothing more; after "--" come another program's words.
	}
	switch len(before) {
	case 1:
		all = a.argValues(c.Arg)
	case 2:
		all = a.argValues(c.Arg2)
	}
	if strings.HasPrefix(cur, "-") {
		all = append(all, "--help")
		if c.Name == "run" {
			all = append(all, "--")
		}
	}
	return withPrefix(all, cur)
}

// argValues lists the values an argument of kind key takes, if known.
func (a *App) argValues(key msgKey) []string {
	switch key {
	case msgArgName:
		return a.profileNames()
	case msgArgEmail:
		return a.profileEmails()
	case msgArgOnOff:
		return []string{"on", "off"}
	case msgArgLanguage:
		return []string{"en", "vi", "auto"}
	case msgArgCommand:
		return a.commandNames()
	case msgArgLong:
		return []string{"-l", jsonFlag}
	case msgArgShell:
		return []string{"powershell", "bash", "zsh"}
	}
	return nil
}

func (a *App) commandNames() []string {
	names := make([]string, 0, len(commands))
	for i := range commands {
		names = append(names, commands[i].Name)
	}
	return names
}

func (a *App) profileNames() []string {
	list, _ := a.store.List()
	names := make([]string, 0, len(list))
	for i := range list {
		names = append(names, list[i].Name)
	}
	return names
}

func (a *App) profileEmails() []string {
	list, _ := a.store.List()
	var emails []string
	for i := range list {
		if e := list[i].Account.Email; e != "" && !slices.Contains(emails, e) {
			emails = append(emails, e)
		}
	}
	return emails
}

// withPrefix keeps the candidates starting with prefix, ignoring case, once each.
func withPrefix(all []string, prefix string) []string {
	var out []string
	p := strings.ToLower(prefix)
	for _, c := range all {
		if strings.HasPrefix(strings.ToLower(c), p) && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}
