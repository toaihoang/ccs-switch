# ccs - công cụ chuyển tài khoản Claude Code

[English](README.md) | Tiếng Việt

`ccs` lưu đăng nhập của nhiều tài khoản Claude và chuyển Claude Code (CLI và VS Code) qua lại giữa chúng ngay lập tức. Mỗi lúc chỉ dùng một tài khoản; cài đặt, skill và bộ nhớ của Claude Code vẫn dùng chung.

## Cài đặt

Máy cần cài [Claude Code](https://claude.com/claude-code) trước. Không cần công cụ lập trình, không cần quyền quản trị.

### Windows

1. Nhận file `ccs.exe` từ người chia sẻ cho bạn.
2. Nhấp đúp vào `ccs.exe`.
   - Nếu Windows hiện **Windows protected your PC**, bấm **More info**, rồi **Run anyway**. Windows hiện thông báo này với mọi chương trình chưa được ký số.
3. Nhấn **Enter** để cài. ccs tự chép vào `%LOCALAPPDATA%\Programs\ccs` và thêm thư mục đó vào `PATH`. Nếu bạn đang đăng nhập Claude Code, ccs sẽ hỏi có lưu luôn tài khoản đó không.
4. Mở một cửa sổ terminal **mới** (PowerShell, Command Prompt hoặc terminal trong VS Code) rồi chạy:

   ```
   ccs login ban@example.com
   ```

   Làm lại cho từng tài khoản. Từ đó trở đi, chỉ cần gõ `ccs` để chuyển tài khoản.

Cài xong có thể xóa file `ccs.exe` vừa tải về. Muốn cập nhật, nhấp đúp file `ccs.exe` mới và cài lại.

### Linux

```sh
chmod +x ccs
./ccs install    # chép ccs vào ~/.local/bin
```

### Gỡ cài đặt

Chạy `ccs uninstall`. Các tài khoản đã lưu vẫn nằm trong `~/.claude-switch` (`%USERPROFILE%\.claude-switch` trên Windows); xóa thư mục đó nếu muốn xóa cả chúng.

## Thêm tài khoản

Làm cho từng tài khoản.

**Cách nhanh:** chạy `ccs login <email>`. Trình duyệt mở ra với email điền sẵn; đăng nhập xong, ccs tự lưu profile đặt tên theo email. Tài khoản đang dùng trước đó được lưu lại trước.

**Cách thủ công:**

1. Trong Claude Code, chạy `/login` bằng tài khoản đó.
2. Chạy `ccs add` để lưu với tên là email (ví dụ `alice@example.com`), hoặc `ccs add <tên>` để tự đặt tên.

## Sử dụng

| Lệnh | Tác dụng |
|---|---|
| `ccs` | Mở menu: gõ số để chuyển, nhấn Enter để thoát |
| `ccs alice@example.com` hoặc `ccs alice` | Chuyển ngay (chỉ cần phần đầu tên nếu không trùng) |
| `ccs ls` | Liệt kê tài khoản đã lưu (`*` là tài khoản đang dùng) |
| `ccs current` | Hiện tài khoản đang dùng |
| `ccs rm alice` | Xóa tài khoản đã lưu |
| `ccs login [email]` | Đăng nhập tài khoản mới qua `claude auth login` và tự lưu |
| `ccs logout` | Đăng xuất tài khoản đang dùng (`claude auth logout`) và xóa profile của nó |
| `ccs install` | Cài hoặc cập nhật ccs (giống nhấp đúp `ccs.exe`) |
| `ccs uninstall` | Gỡ ccs; các tài khoản đã lưu vẫn được giữ |
| `ccs lang [en\|vi\|auto]` | Xem hoặc đổi ngôn ngữ hiển thị |
| `ccs --help`, `ccs help <lệnh>`, `ccs <lệnh> -h` | Xem hướng dẫn chung hoặc của từng lệnh |
| `ccs -v`, `ccs version` | Xem phiên bản |

Bí danh: `list` = `ls`, `whoami` = `current`, `save` = `add`, `remove` = `rm`, `language` = `lang`.

Sau khi chuyển tài khoản: mở session Claude Code mới, hoặc chạy **Developer: Reload Window** trong VS Code.

Khi ccs hỏi `[y/N]`, có thể trả lời `y` hoặc `c` (có).

## Ngôn ngữ

ccs có tiếng Anh và tiếng Việt, chọn ngôn ngữ theo thứ tự:

1. Biến môi trường `CCS_LANG` (`en` hoặc `vi`), dùng cho một lần chạy hoặc một máy.
2. Lựa chọn đã lưu bằng `ccs lang vi` hoặc `ccs lang en` (lưu trong `~/.claude-switch/config.json`).
3. Ngôn ngữ hệ thống. Trên Windows, ccs dùng tiếng Việt khi ngôn ngữ hiển thị **hoặc** định dạng vùng (Region) là tiếng Việt; trên Linux, ccs đọc `LC_ALL`, `LC_MESSAGES` và `LANG`.
4. Tiếng Anh.

Chạy `ccs lang` để xem ngôn ngữ đang dùng và nguồn của nó, `ccs lang auto` để quay lại theo hệ thống.

## Cách hoạt động

- Đăng nhập của Claude Code gồm file `~/.claude/.credentials.json` (token) và khóa `oauthAccount` trong `~/.claude.json` (email, tổ chức). Nếu đặt `CLAUDE_CONFIG_DIR`, cả hai nằm trong thư mục đó.
- `ccs add` chép cả hai vào `~/.claude-switch/profiles/<tên>/`.
- `ccs <tên>` trước tiên lưu token đang dùng về profile của nó (Claude Code tự làm mới token, nên bản lưu phải luôn được cập nhật), rồi ghi profile được chọn vào. Chỉ khóa `oauthAccount` của `.claude.json` bị thay, mọi khóa khác giữ nguyên. Mọi file được ghi an toàn (ghi file tạm rồi đổi tên).
- Lần đầu sử dụng, đăng nhập gốc được sao lưu vào `~/.claude-switch/backup/`.
- `ccs login` và `ccs logout` gọi `claude auth login` và `claude auth logout` của Claude Code CLI (cần có lệnh `claude` trong `PATH`). Kiểm tra đúng tài khoản trên trình duyệt trước khi bấm **Authorize**; nếu claude.ai đang đăng nhập tài khoản khác, hãy mở link trong cửa sổ ẩn danh.
- Không cần `ccs logout` trước `ccs login`. Đăng xuất có thể thu hồi token của tài khoản, nên `ccs logout` xóa luôn profile của nó; chỉ dùng khi muốn bỏ hẳn tài khoản khỏi máy.

## Giới hạn

- Chỉ hỗ trợ Windows và Linux. macOS lưu token trong Keychain nên ccs chưa hỗ trợ.
- Token đã lưu là file thường, được bảo vệ giống file `.credentials.json` gốc.
- File chạy chưa được ký số, nên Windows SmartScreen sẽ cảnh báo ở lần chạy đầu (xem [Cài đặt](#windows)).
- Session Claude Code đang chạy vẫn giữ token cũ trong bộ nhớ và có thể ghi lại khi làm mới, vì vậy hãy mở session mới sau khi chuyển tài khoản.

## Phát triển

Hướng dẫn build, cấu trúc mã nguồn, quy ước code và cách thêm bản dịch nằm trong [README.md](README.md#development) (tiếng Anh).

## Giấy phép

Phát hành theo [giấy phép MIT](../../LICENSE) © 2026 ToaiHV. Bạn được dùng, sửa và phân phối lại ccs, kể cả cho mục đích thương mại, miễn là giữ nguyên thông báo bản quyền và giấy phép. Phần mềm được cung cấp nguyên trạng, không kèm bảo hành.
