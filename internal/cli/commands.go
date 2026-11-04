package cli

import (
	"fmt"
	"slices"
	"strings"
)

// Help groups, in display order.
const (
	groupSwitch = "CHUYỂN TÀI KHOẢN"
	groupAuth   = "ĐĂNG NHẬP"
	groupOther  = "KHÁC"
)

var groups = []string{groupSwitch, groupAuth, groupOther}

// example is one line of a command's examples in help output.
type example struct {
	Line    string
	Comment string
}

// command describes one sub-command. Help, argument checks and reserved
// profile names are all generated from the commands table.
type command struct {
	Name    string
	Aliases []string
	// Args is "" for no argument, "[x]" for an optional one and "<x>" for a
	// required one.
	Args     string
	Group    string
	Short    string
	Long     string
	Examples []example
}

var commands = []command{
	{
		Name:  "use",
		Args:  "<tên>",
		Group: groupSwitch,
		Short: "Chuyển sang tài khoản đã lưu",
		Long: "Lưu token mới nhất của tài khoản đang dùng về profile của nó, rồi nạp tài khoản <tên> cho Claude Code.\n" +
			"Có thể gõ thẳng 'ccs <tên>' và chỉ cần phần đầu tên nếu không trùng profile khác (không phân biệt hoa/thường).\n" +
			"Sau khi chuyển: mở session Claude Code mới, hoặc chạy 'Developer: Reload Window' trong VS Code.",
		Examples: []example{
			{"ccs use alice@example.com", "Gõ đủ tên"},
			{"ccs alice", "Gõ tắt, không cần chữ use"},
		},
	},
	{
		Name:     "ls",
		Aliases:  []string{"list"},
		Group:    groupSwitch,
		Short:    "Liệt kê tài khoản đã lưu",
		Long:     "Hiện bảng tài khoản đã lưu: tên profile, email, gói và ngày đăng nhập hết hạn. Dấu * là tài khoản đang dùng.",
		Examples: []example{{"ccs ls", ""}},
	},
	{
		Name:     "current",
		Aliases:  []string{"whoami"},
		Group:    groupSwitch,
		Short:    "Hiện tài khoản đang dùng",
		Long:     "In tên profile, email và gói của tài khoản Claude Code đang đăng nhập.",
		Examples: []example{{"ccs current", ""}},
	},
	{
		Name:    "add",
		Aliases: []string{"save"},
		Args:    "[tên]",
		Group:   groupSwitch,
		Short:   "Lưu tài khoản đang đăng nhập thành profile",
		Long:    "Lưu tài khoản Claude Code đang đăng nhập. Bỏ trống [tên] thì dùng email làm tên profile.",
		Examples: []example{
			{"ccs add", "Tên profile = email"},
			{"ccs add work", "Tự đặt tên"},
		},
	},
	{
		Name:     "rm",
		Aliases:  []string{"remove"},
		Args:     "<tên>",
		Group:    groupSwitch,
		Short:    "Xóa tài khoản đã lưu",
		Long:     "Xóa profile đã lưu (có hỏi xác nhận). Tài khoản đang đăng nhập trong Claude Code không bị ảnh hưởng.",
		Examples: []example{{"ccs rm bob", ""}},
	},
	{
		Name:  "login",
		Args:  "[email]",
		Group: groupAuth,
		Short: "Đăng nhập tài khoản mới và tự lưu profile",
		Long: "Lưu tài khoản đang dùng, chạy 'claude auth login' (mở trình duyệt, điền sẵn [email]) rồi lưu tài khoản mới thành profile tên = email.\n" +
			"Trên trình duyệt, kiểm tra đúng tài khoản trước khi bấm Authorize; nếu claude.ai đang đăng nhập tài khoản khác, dán link vào cửa sổ ẩn danh.",
		Examples: []example{{"ccs login bob@example.com", ""}},
	},
	{
		Name:  "logout",
		Group: groupAuth,
		Short: "Đăng xuất tài khoản đang dùng và xóa profile",
		Long: "Chạy 'claude auth logout' rồi xóa profile của tài khoản đó, vì đăng xuất có thể thu hồi token đã lưu.\n" +
			"Không cần dùng khi chỉ muốn đổi tài khoản — dùng 'ccs <tên>' hoặc 'ccs login'.",
		Examples: []example{{"ccs logout", ""}},
	},
	{
		Name:     "help",
		Args:     "[lệnh]",
		Group:    groupOther,
		Short:    "Xem hướng dẫn chung hoặc của một lệnh",
		Long:     "Không có [lệnh]: hướng dẫn chung. Có [lệnh]: hướng dẫn chi tiết lệnh đó (tương đương 'ccs <lệnh> --help').",
		Examples: []example{{"ccs help login", ""}},
	},
	{
		Name:     "version",
		Group:    groupOther,
		Short:    "Xem phiên bản",
		Long:     "In phiên bản của ccs.",
		Examples: []example{{"ccs version", ""}},
	},
}

// findCommand returns the command whose name or alias is name.
func findCommand(name string) (*command, bool) {
	for i := range commands {
		c := &commands[i]
		if c.Name == name || slices.Contains(c.Aliases, name) {
			return c, true
		}
	}
	return nil, false
}

// isCommandName reports whether name is a command name or alias.
func isCommandName(name string) bool {
	_, ok := findCommand(name)
	return ok
}

// usageLine returns "ccs <name> <args>", for example "ccs use <tên>".
func (c *command) usageLine() string {
	return strings.TrimSpace("ccs " + c.Name + " " + c.Args)
}

// checkArgs validates the number of arguments against Args and returns the
// single argument, if any.
func (c *command) checkArgs(rest []string) (string, error) {
	minArgs, maxArgs := 0, 0
	switch {
	case strings.HasPrefix(c.Args, "<"):
		minArgs, maxArgs = 1, 1
	case strings.HasPrefix(c.Args, "["):
		maxArgs = 1
	}

	if len(rest) < minArgs || len(rest) > maxArgs {
		return "", fmt.Errorf("sai cú pháp — cách dùng: %s (xem 'ccs %s --help')", c.usageLine(), c.Name)
	}
	if len(rest) == 1 {
		return rest[0], nil
	}
	return "", nil
}
