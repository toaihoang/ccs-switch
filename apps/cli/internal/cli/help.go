package cli

import (
	"strings"
	"unicode/utf8"

	"claude-switch/internal/i18n"
)

type helpSection struct {
	Title string
	Pairs [][2]string
}

func (a *App) printHelp() {
	a.writeln(a.t(msgHelpTitle))
	a.writeln()

	sections := []helpSection{{
		Title: a.t(msgSecUsage),
		Pairs: [][2]string{
			{"ccs", a.t(msgUsageMenu)},
			{"ccs <" + a.t(msgArgName) + ">", a.t(msgUsageSwitch)},
			{"ccs <" + a.t(msgArgCommand) + "> [" + a.t(msgArgArgument) + "]", a.t(msgUsageRun)},
		},
	}}

	for _, g := range groups {
		s := helpSection{Title: a.t(g)}
		for i := range commands {
			if c := &commands[i]; c.Group == g {
				s.Pairs = append(s.Pairs, [2]string{a.commandLabel(c), a.t(c.Short)})
			}
		}
		sections = append(sections, s)
	}

	// Each language's example switches to the other one.
	langExample := "ccs lang vi"
	if a.lang == i18n.Vietnamese {
		langExample = "ccs lang en"
	}

	sections = append(sections,
		helpSection{
			Title: a.t(msgSecFlags),
			Pairs: [][2]string{
				{"-h, --help", a.t(msgFlagHelp)},
				{"-v, --version", a.t(msgFlagVersion)},
			},
		},
		helpSection{
			Title: a.t(msgSecExamples),
			Pairs: [][2]string{
				{"ccs", a.t(msgExMenu)},
				{"ccs alice", a.t(msgExSwitch)},
				{"ccs login bob@example.com", a.t(msgExLogin)},
				{"ccs ls", a.t(msgExList)},
				{langExample, a.t(msgExLang)},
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

	a.writeln(a.t(msgHelpFooter))
}

func (a *App) printCommandHelp(c *command) {
	a.writeln(a.t(c.Short))
	a.writeln()

	a.section(a.t(msgSecUsage))
	a.writeln("  " + a.usageLine(c))
	if c.Name == "use" {
		a.writeln("  ccs <" + a.t(msgArgName) + ">")
	}
	a.writeln()

	if len(c.Aliases) > 0 {
		a.section(a.t(msgSecAliases))
		a.writeln("  " + strings.Join(c.Aliases, ", "))
		a.writeln()
	}

	a.section(a.t(msgSecDescription))
	for _, line := range strings.Split(a.t(c.Long), "\n") {
		a.writeln("  " + line)
	}
	a.writeln()

	if len(c.Examples) > 0 {
		a.section(a.t(msgSecExamples))
		pairs := make([][2]string, 0, len(c.Examples))
		for _, ex := range c.Examples {
			pairs = append(pairs, [2]string{ex.Line, a.t(ex.Comment)})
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

func (a *App) commandLabel(c *command) string {
	names := append([]string{c.Name}, c.Aliases...)
	return strings.TrimSpace(strings.Join(names, ", ") + " " + a.argLabel(c))
}

func labelWidth(pairs [][2]string) int {
	width := 0
	for _, p := range pairs {
		width = max(width, utf8.RuneCountInString(p[0]))
	}
	return width
}
