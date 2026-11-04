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

### Kiểm tra code

Dùng [golangci-lint v2](https://golangci-lint.run) với cấu hình `.golangci.yml` (errcheck, govet, staticcheck, gosec, revive, gocritic, errorlint, ... + gofmt/goimports).

```powershell
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest   # một lần
.\scripts\check.ps1             # toàn bộ
.\scripts\check.ps1 -Fix        # tự sửa format trước
.\scripts\check.ps1 -SkipBuild  # chỉ kiểm tra
go test ./...                   # chỉ test
```

Test chạy hoàn toàn trong thư mục tạm, không đụng đăng nhập thật. Mọi `//nolint` phải ghi rõ linter và lý do (nolintlint).

### Phát hành

Phiên bản lấy từ git tag: `git tag v1.3.0` rồi `.\scripts\check.ps1` → `ccs -v` in `v1.3.0`.

## Giới hạn

- Windows / Linux. macOS lưu token trong Keychain nên không hỗ trợ.
- Token được lưu dạng file thường, cùng mức bảo vệ với `.credentials.json` gốc.
- Session Claude Code đang chạy vẫn giữ token cũ trong bộ nhớ và có thể ghi lại khi làm mới — vì vậy hãy mở session mới sau khi chuyển.
