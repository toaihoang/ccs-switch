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
	a.println("ccs — Chuyển nhanh giữa các tài khoản Claude Code (CLI + VS Code)")
	a.println()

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
		for _, c := range commands {
			if c.Group == g {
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

	a.println("Xem chi tiết từng lệnh: 'ccs help <lệnh>' hoặc 'ccs <lệnh> --help'.")
}

func (a *App) printCommandHelp(c command) {
	a.println(c.Short)
	a.println()

	a.section("CÁCH DÙNG")
	a.println("  " + c.usageLine())
	if c.Name == "use" {
		a.println("  ccs <tên>")
	}
	a.println()

	if len(c.Aliases) > 0 {
		a.section("BÍ DANH")
		a.println("  " + strings.Join(c.Aliases, ", "))
		a.println()
	}

	a.section("MÔ TẢ")
	for _, line := range strings.Split(c.Long, "\n") {
		a.println("  " + line)
	}
	a.println()

	if len(c.Examples) > 0 {
		a.section("VÍ DỤ")
		pairs := make([][2]string, 0, len(c.Examples))
		for _, ex := range c.Examples {
			pairs = append(pairs, [2]string{ex.Line, ex.Comment})
		}
		a.printPairs(pairs, labelWidth(pairs))
	}
}

func (a *App) printVersion() {
	a.printf("ccs %s\n", a.version)
}

func (a *App) section(title string) {
	if a.color {
		title = "\x1b[1m" + title + "\x1b[0m"
	}
	a.println(title)
}

// printPairs prints two columns, the left one padded to width, then a blank line.
func (a *App) printPairs(pairs [][2]string, width int) {
	for _, p := range pairs {
		line := "  " + p[0]
		if p[1] != "" {
			line += strings.Repeat(" ", width-utf8.RuneCountInString(p[0])+3) + p[1]
		}
		a.println(line)
	}
	a.println()
}

// commandLabel is the left column of the command list, e.g. "ls, list" or "add, save [tên]".
func commandLabel(c command) string {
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
