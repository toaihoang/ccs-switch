# ccs — chuyển tài khoản Claude Code

Lưu đăng nhập của nhiều tài khoản Claude và hoán đổi tức thì cho Claude Code (CLI + VS Code). Mỗi lúc một tài khoản; settings, skills, memory dùng chung.

## Cài đặt

Cần [Go](https://go.dev/dl/) 1.22+ (`winget install GoLang.Go`).

```powershell
cd <thư mục mã nguồn ccs>
.\scripts\check.ps1          # kiểm tra + build ra bin\ccs.exe
```

Hoặc build tay:

```powershell
go build -trimpath -ldflags "-s -w -X main.version=1.2.0" -o bin\ccs.exe .\cmd\ccs
```

Thêm thư mục `bin` vào PATH user để gọi `ccs` từ mọi nơi. `-trimpath` để exe không chứa đường dẫn máy build.

## Thêm tài khoản (làm cho từng tài khoản)

**Cách nhanh:** `ccs login <email>` — mở trình duyệt (email điền sẵn), đăng nhập xong tự lưu profile tên = email. Tài khoản đang dùng được lưu lại trước khi đăng nhập.

**Hoặc thủ công:**

1. Trong Claude Code: `/login` bằng tài khoản đó
2. `ccs add` (lấy email làm tên, vd. `alice@example.com`) hoặc `ccs add <tên>` để tự đặt tên

## Dùng

| Lệnh | Việc làm |
|---|---|
| `ccs` | Menu: gõ số để chuyển, Enter để thoát |
| `ccs alice@example.com` hoặc `ccs alice` | Chuyển ngay (gõ phần đầu tên là đủ nếu không trùng) |
| `ccs ls` | Danh sách (`*` = đang dùng) |
| `ccs current` | Tài khoản đang dùng |
| `ccs rm alice` | Xóa tài khoản đã lưu |
| `ccs login [email]` | Đăng nhập tài khoản mới qua `claude auth login`, tự lưu profile |
| `ccs logout` | Đăng xuất tài khoản đang dùng (`claude auth logout`) và xóa profile của nó |
| `ccs --help`, `ccs help <lệnh>`, `ccs <lệnh> -h` | Hướng dẫn chung / chi tiết từng lệnh |
| `ccs -v`, `ccs version` | Phiên bản |

Bí danh: `list` = `ls`, `whoami` = `current`, `save` = `add`, `remove` = `rm`.

Sau khi chuyển: mở session Claude Code mới, hoặc trong VS Code chạy **Developer: Reload Window**.

## Cách hoạt động

- Đăng nhập của Claude Code gồm `~/.claude/.credentials.json` (token) và khóa `oauthAccount` trong `~/.claude.json` (email, tổ chức). Nếu đặt `CLAUDE_CONFIG_DIR` thì cả hai nằm trong thư mục đó.
- `ccs add` sao chép hai thứ này vào `~/.claude-switch/profiles/<tên>/`.
- `ccs <tên>` trước tiên lưu token đang dùng về profile của nó (Claude Code tự làm mới token, nên bản lưu phải được cập nhật), rồi ghi profile đích vào. Chỉ khóa `oauthAccount` của `.claude.json` bị thay; các khóa khác giữ nguyên. Mọi file được ghi atomic (file tạm + rename).
- Lần đầu chạy, bản gốc được sao lưu vào `~/.claude-switch/backup/`.
- `ccs login` / `ccs logout` gọi `claude auth login` / `claude auth logout` của Claude Code CLI (cần lệnh `claude` trong PATH). Trên trình duyệt, kiểm tra đúng tài khoản trước khi bấm Authorize — nếu claude.ai đang đăng nhập tài khoản khác, dán link vào cửa sổ ẩn danh.
- Không cần `ccs logout` trước `ccs login`. Logout có thể thu hồi token nên profile của tài khoản đó bị xóa luôn; chỉ dùng khi muốn bỏ hẳn tài khoản khỏi máy.

## Phát triển

### Cấu trúc

```
cmd/ccs/              Điểm vào: main() + version (gắn lúc build bằng -ldflags)
internal/
  cli/                Giao diện dòng lệnh: phân tích lệnh, help, bảng, menu, các lệnh
  profile/            Kho profile trong ~/.claude-switch (lưu, đọc, tìm, sao lưu)
  claude/             Đăng nhập Claude Code trên đĩa + gọi 'claude auth ...'
  atomicfile/         Ghi file an toàn (file tạm + rename)
scripts/check.ps1     gofmt -> go vet -> golangci-lint -> go test -> build
.golangci.yml         Cấu hình lint
```

Phụ thuộc một chiều: `cli` → `profile` → `claude` → `atomicfile`. Package trong `internal/` không import được từ module khác.

Thêm lệnh mới: khai báo trong `internal/cli/commands.go` (help, kiểm tra tham số và tên cấm tự sinh từ đây), viết hàm `cmdXxx` trong `internal/cli/actions.go`, nối vào `runCommand` trong `internal/cli/app.go`.

### Convention

Code theo các chuẩn chung của cộng đồng Go:

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Google Go Style Guide](https://google.github.io/styleguide/go/)
- [Go Doc Comments](https://go.dev/doc/comment)

Tóm tắt các quy tắc chính:

- **Format:** `gofumpt` (chặt hơn `gofmt`) + `goimports`. Import chia 2 nhóm: thư viện chuẩn, rồi `claude-switch/...`.
- **Doc comment:** bắt buộc cho mọi định danh **exported** và mọi package (`doc.go` cho package nhiều file). Là câu hoàn chỉnh, bắt đầu bằng chính tên đó, kết thúc bằng dấu chấm.
- **Comment nội bộ:** chỉ viết khi nói được điều code không tự nói — *vì sao*, ràng buộc, trường hợp đặc biệt. Không diễn đạt lại tên hàm (`// hasHelpFlag reports whether args ask for help` là thừa).
- **Lỗi:** chuỗi lỗi viết thường, không chấm câu; bọc bằng `%w`; so sánh bằng `errors.Is`; lỗi sentinel tên `ErrXxx`. Chỉ khi in ra màn hình mới viết hoa (`formatError`).
- **Context:** hàm chạy tiến trình ngoài nhận `ctx context.Context` làm tham số đầu; Ctrl+C hủy được.
- **Test:** dạng bảng với `t.Run`, thông báo kiểu `Hàm(input) = got, want want`, helper gọi `t.Helper()`, dùng `t.TempDir()`/`t.Context()`.
- **Không có biến toàn cục có trạng thái:** mọi phụ thuộc đi qua struct `App`.

### Công cụ kiểm tra

| Công cụ | Kiểm tra gì | Lệnh |
|---|---|---|
| `gofmt` / `gofumpt` / `goimports` | Format, thứ tự import | `golangci-lint fmt` |
| `go vet` | Lỗi thường gặp (printf sai, copy lock, ...) | `go vet ./...` |
| [golangci-lint](https://golangci-lint.run) | ~25 linter: staticcheck, revive (golint), godot, godoclint, gocritic, gosec, errorlint, errname, ... — cấu hình trong `.golangci.yml` | `golangci-lint run` |
| [govulncheck](https://go.dev/doc/security/vuln/) | Lỗ hổng đã công bố trong std/dependency | `govulncheck ./...` |
| `go test` | Unit + end-to-end test (thư mục tạm, không đụng đăng nhập thật) | `go test ./...` |
| `go doc` | Xem doc comment như người dùng package thấy | `go doc -all ./internal/profile` |

```powershell
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest   # một lần
go install golang.org/x/vuln/cmd/govulncheck@latest                        # một lần
.\scripts\check.ps1             # chạy tất cả theo thứ tự trên rồi build
.\scripts\check.ps1 -Fix        # tự sửa format trước
.\scripts\check.ps1 -SkipBuild  # chỉ kiểm tra
```

Mọi `//nolint` phải ghi rõ linter và lý do (nolintlint).

### Phát hành

Phiên bản lấy từ git tag: `git tag v1.3.0` rồi `.\scripts\check.ps1` → `ccs -v` in `v1.3.0`.

## Giới hạn

- Windows / Linux. macOS lưu token trong Keychain nên không hỗ trợ.
- Token được lưu dạng file thường, cùng mức bảo vệ với `.credentials.json` gốc.
- Session Claude Code đang chạy vẫn giữ token cũ trong bộ nhớ và có thể ghi lại khi làm mới — vì vậy hãy mở session mới sau khi chuyển.
