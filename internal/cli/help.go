package cli

import (
	"strings"
	"unicode/utf8"
)

type helpSection struct {
	Title string
	Pairs [][2]string
}

func (a *App) printHelp() {
	a.writeln("ccs - switch Claude Code (CLI and VS Code) between saved accounts")
	a.writeln()

	sections := []helpSection{{
		Title: "USAGE",
		Pairs: [][2]string{
			{"ccs", "Open the account menu"},
			{"ccs <name>", "Switch to account <name>"},
			{"ccs <command> [argument]", "Run a command"},
		},
	}}

	for _, g := range groups {
		s := helpSection{Title: g}
		for i := range commands {
			if c := &commands[i]; c.Group == g {
				s.Pairs = append(s.Pairs, [2]string{commandLabel(c), c.Short})
			}
		}
		sections = append(sections, s)
	}

	sections = append(sections,
		helpSection{
			Title: "FLAGS",
			Pairs: [][2]string{
				{"-h, --help", "Show help"},
				{"-v, --version", "Show the version"},
			},
		},
		helpSection{
			Title: "EXAMPLES",
			Pairs: [][2]string{
				{"ccs", "Pick an account from the menu"},
				{"ccs alice", "Switch to alice@example.com"},
				{"ccs login bob@example.com", "Log in and save a new account"},
				{"ccs ls", "List saved accounts"},
			},
		},
	)

	// One width for every section keeps the description column aligned.
	width := 0
	for _, s := range sections {
		width = max(width, labelWidth(s.Pairs))
	}
	for _, s := range sections {
		a.section(s.Title)
		a.printPairs(s.Pairs, width)
	}

	a.writeln("Run 'ccs help <command>' or 'ccs <command> --help' for details on a command.")
}

func (a *App) printCommandHelp(c *command) {
	a.writeln(c.Short)
	a.writeln()

	a.section("USAGE")
	a.writeln("  " + c.usageLine())
	if c.Name == "use" {
		a.writeln("  ccs <name>")
	}
	a.writeln()

	if len(c.Aliases) > 0 {
		a.section("ALIASES")
		a.writeln("  " + strings.Join(c.Aliases, ", "))
		a.writeln()
	}

	a.section("DESCRIPTION")
	for _, line := range strings.Split(c.Long, "\n") {
		a.writeln("  " + line)
	}
	a.writeln()

	if len(c.Examples) > 0 {
		a.section("EXAMPLES")
		pairs := make([][2]string, 0, len(c.Examples))
		for _, ex := range c.Examples {
			pairs = append(pairs, [2]string{ex.Line, ex.Comment})
		}
		a.printPairs(pairs, labelWidth(pairs))
	}
}

func (a *App) printVersion() {
	a.writef("ccs %s\n", a.version)
}

func (a *App) section(title string) {
	if a.color {
		title = "\x1b[1m" + title + "\x1b[0m"
	}
	a.writeln(title)
}

func (a *App) printPairs(pairs [][2]string, width int) {
	for _, p := range pairs {
		line := "  " + p[0]
		if p[1] != "" {
			line += strings.Repeat(" ", width-utf8.RuneCountInString(p[0])+3) + p[1]
		}
		a.writeln(line)
	}
	a.writeln()
}

func commandLabel(c *command) string {
	names := append([]string{c.Name}, c.Aliases...)
	return strings.TrimSpace(strings.Join(names, ", ") + " " + c.Args)
}

func labelWidth(pairs [][2]string) int {
	width := 0
	for _, p := range pairs {
		width = max(width, utf8.RuneCountInString(p[0]))
	}
	return width
}
