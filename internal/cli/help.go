package cli

import (
	"strings"
	"unicode/utf8"
)

// helpSection is a titled list of two-column rows in help output.
type helpSection struct {
	Title string
	Pairs [][2]string
}

// printHelp prints the general help page.
func (a *App) printHelp() {
	a.writeln("ccs — Chuyển nhanh giữa các tài khoản Claude Code (CLI + VS Code)")
	a.writeln()

	sections := []helpSection{{
		Title: "CÁCH DÙNG",
		Pairs: [][2]string{
			{"ccs", "Mở menu chọn tài khoản"},
			{"ccs <tên>", "Chuyển nhanh sang tài khoản <tên>"},
			{"ccs <lệnh> [tham số]", "Chạy một lệnh"},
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
			Title: "TÙY CHỌN",
			Pairs: [][2]string{
				{"-h, --help", "Xem hướng dẫn"},
				{"-v, --version", "Xem phiên bản"},
			},
		},
		helpSection{
			Title: "VÍ DỤ",
			Pairs: [][2]string{
				{"ccs", "Chọn tài khoản từ menu"},
				{"ccs alice", "Chuyển sang alice@example.com"},
				{"ccs login bob@example.com", "Đăng nhập và lưu tài khoản mới"},
				{"ccs ls", "Xem các tài khoản đã lưu"},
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

	a.writeln("Xem chi tiết từng lệnh: 'ccs help <lệnh>' hoặc 'ccs <lệnh> --help'.")
}

// printCommandHelp prints the help page of one command.
func (a *App) printCommandHelp(c *command) {
	a.writeln(c.Short)
	a.writeln()

	a.section("CÁCH DÙNG")
	a.writeln("  " + c.usageLine())
	if c.Name == "use" {
		a.writeln("  ccs <tên>")
	}
	a.writeln()

	if len(c.Aliases) > 0 {
		a.section("BÍ DANH")
		a.writeln("  " + strings.Join(c.Aliases, ", "))
		a.writeln()
	}

	a.section("MÔ TẢ")
	for _, line := range strings.Split(c.Long, "\n") {
		a.writeln("  " + line)
	}
	a.writeln()

	if len(c.Examples) > 0 {
		a.section("VÍ DỤ")
		pairs := make([][2]string, 0, len(c.Examples))
		for _, ex := range c.Examples {
			pairs = append(pairs, [2]string{ex.Line, ex.Comment})
		}
		a.printPairs(pairs, labelWidth(pairs))
	}
}

// printVersion prints "ccs <version>".
func (a *App) printVersion() {
	a.writef("ccs %s\n", a.version)
}

// section prints a help section title, bold when the terminal supports it.
func (a *App) section(title string) {
	if a.color {
		title = "\x1b[1m" + title + "\x1b[0m"
	}
	a.writeln(title)
}

// printPairs prints two columns, the left one padded to width, followed by a
// blank line.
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

// commandLabel returns the left column of the command list, for example
// "ls, list" or "add, save [tên]".
func commandLabel(c *command) string {
	names := append([]string{c.Name}, c.Aliases...)
	return strings.TrimSpace(strings.Join(names, ", ") + " " + c.Args)
}

// labelWidth returns the widest left column in pairs, counted in runes.
func labelWidth(pairs [][2]string) int {
	width := 0
	for _, p := range pairs {
		width = max(width, utf8.RuneCountInString(p[0]))
	}
	return width
}
