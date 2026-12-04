# toa - công cụ chuyển tài khoản Claude Code

[English](README.md) | Tiếng Việt

`toa` lưu đăng nhập của nhiều tài khoản Claude và chuyển Claude Code (CLI và VS Code) qua lại giữa chúng ngay lập tức. Mỗi lúc chỉ dùng một tài khoản; cài đặt, skill và bộ nhớ của Claude Code vẫn dùng chung.

## Cài đặt

Máy cần cài [Claude Code](https://claude.com/claude-code) trước. Không cần công cụ lập trình, không cần quyền quản trị.

### Windows (không cần gõ lệnh)

1. **Tải về và mở** `toa.exe` bằng cách nhấp đúp.
   Nếu Windows hiện **Windows protected your PC**, bấm **More info**, rồi **Run anyway**. Windows hiện thông báo này với mọi chương trình chưa được ký số.
2. **Nhấn Enter** để cài, rồi trả lời các câu hỏi ngay trong cửa sổ đó:
   - Nếu bạn đang đăng nhập Claude Code, nhấn Enter để lưu luôn tài khoản đó.
   - Nhấn Enter để thêm tài khoản khác. Trình duyệt mở ra; đăng nhập bằng tài khoản đó, bấm **Authorize** rồi quay lại cửa sổ. Làm lại cho từng tài khoản.
3. **Chuyển tài khoản bất cứ lúc nào:** bấm biểu tượng **Toa** cạnh đồng hồ rồi chọn tài khoản, hoặc mở **Toa** trong Start menu, chọn tài khoản bằng phím mũi tên rồi nhấn Enter.

Trình cài đặt chép toa vào `%LOCALAPPDATA%\Programs\toa`, thêm vào `PATH`, tạo lối tắt **Toa** trong Start menu và đưa toa vào **Settings > Apps**. Cài xong có thể xóa file `toa.exe` vừa tải về. Muốn cập nhật, nhấp đúp file `toa.exe` mới hơn và cài lại.

### Bằng một lệnh (dành cho dev)

```powershell
# Windows, trong PowerShell
irm https://toa-switch.pages.dev/install.ps1 | iex
```

```sh
# macOS và Linux
curl -fsSL https://toa-switch.pages.dev/install.sh | sh
```

Script tự chọn bản phù hợp với CPU, đối chiếu với mã SHA-256 đã công bố (nếu không khớp thì dừng, không cài gì) rồi chạy `toa install`. Muốn đọc script trước khi chạy: [install.ps1](https://toa-switch.pages.dev/install.ps1), [install.sh](https://toa-switch.pages.dev/install.sh).

Trên macOS, nếu `~/.local/bin` chưa có trong `PATH` (trình cài Claude Code bản native thường đã thêm sẵn), hãy chạy `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile` rồi mở terminal mới.

### macOS và Linux (thủ công)

```sh
chmod +x toa
xattr -d com.apple.quarantine toa   # chỉ trên macOS, với file tải bằng trình duyệt
./toa install    # chép toa vào ~/.local/bin
```

macOS chặn chương trình tải bằng trình duyệt mà chưa được Apple công chứng (notarize); lệnh `xattr` gỡ dấu chặn đó. Cài bằng lệnh ở trên thì không cần bước này.

### Gỡ cài đặt

Trên Windows, vào **Settings > Apps**, tìm **Toa** và bấm **Uninstall**. Ở mọi hệ điều hành, bạn cũng có thể chạy `toa uninstall`. Các tài khoản đã lưu vẫn nằm trong `~/.toa` (`%USERPROFILE%\.toa` trên Windows); xóa thư mục đó nếu muốn xóa cả chúng.

## Thêm tài khoản

Làm cho từng tài khoản.

**Cách nhanh:** chạy `toa login <email>`. Trình duyệt mở ra với email điền sẵn; đăng nhập xong, toa tự lưu profile đặt tên theo email. Tài khoản đang dùng trước đó được lưu lại trước.

**Cách thủ công:**

1. Trong Claude Code, chạy `/login` bằng tài khoản đó.
2. Chạy `toa add` để lưu với tên là email (ví dụ `alice@example.com`), hoặc `toa add <tên>` để tự đặt tên.

## Sử dụng

| Lệnh | Tác dụng |
|---|---|
| `toa` | Mở menu (cũng là lối tắt **Toa** trong Start menu): ↑↓ để chọn, Enter để chuyển, gõ một phần tên, email hoặc nhãn để lọc, gõ số để nhảy tới dòng đó, `+` để thêm tài khoản, Esc để đóng. Khi đầu vào hoặc đầu ra không phải terminal, toa hỏi số như trước (`A` để thêm tài khoản) |
| `toa alice@example.com` hoặc `toa alice` | Chuyển ngay (chỉ cần phần đầu tên nếu không trùng) |
| `toa ls` | Mỗi tài khoản đã lưu một dòng: tên, email, nhãn, gói, mức dùng 5 giờ và tuần (`●` là tài khoản đang dùng); tài khoản cần xử lý được liệt kê bên dưới |
| `toa ls -l` | Thẻ chi tiết cho từng tài khoản, kèm giờ đặt lại và hạn đăng nhập |
| `toa ls --json` | Cùng nội dung dạng JSON cho script: tên, email, nhãn, tổ chức, gói, đang dùng, cần đăng nhập lại, hạn đăng nhập và mức dùng; không bao giờ có token |
| `toa run [tên] [-- lệnh]` | Mở Claude Code bằng tài khoản khác ngay trong terminal này, cùng lúc với tài khoản đang dùng; không ghi tên thì dùng tài khoản trong file `.toa` |
| `toa refresh [tên]` | Gia hạn ngay đăng nhập đã lưu (toa cũng tự gia hạn các đăng nhập sắp hết hạn) |
| `toa label dev R1 Concepts` | Gắn nhãn cho tài khoản, ví dụ tên công ty trả tiền cho nó; hiện trên thẻ và thanh trạng thái (`--clear` để xóa) |
| `toa rename dev@r1concepts.com work` | Đặt tên profile ngắn hơn cho tài khoản đã lưu, rồi chuyển bằng `toa work` |
| `toa current` | Hiện tài khoản đang dùng |
| `toa rm alice` | Xóa tài khoản đã lưu |
| `toa login [email]` | Đăng nhập tài khoản mới qua `claude auth login` và tự lưu |
| `toa logout` | Đăng xuất tài khoản đang dùng (`claude auth logout`) và xóa profile của nó |
| `toa install` | Cài hoặc cập nhật toa (giống nhấp đúp `toa.exe`) |
| `toa update` | Tải bản mới nhất từ trang web, kiểm tra mã SHA-256 rồi cài |
| `toa statusline on\|off` | Hiện tài khoản đang dùng và mức dùng 5 giờ, tuần trên thanh trạng thái của Claude Code |
| `toa schedule [on\|off]` | Tự gia hạn đăng nhập đã lưu ở chế độ nền, kể cả khi bạn không mở toa trong nhiều tuần |
| `toa tray [on\|off]` | Hiện toa ở khay hệ thống Windows: rê chuột để xem tài khoản đang dùng và mức dùng, bấm để chuyển |
| `toa doctor` | Kiểm tra toa cũ hoặc trùng trong PATH, tài khoản cần đăng nhập lại và các lỗi cài đặt khác |
| `toa uninstall` | Gỡ toa; các tài khoản đã lưu vẫn được giữ |
| `toa lang [en\|vi\|auto]` | Xem hoặc đổi ngôn ngữ hiển thị |
| `toa completion powershell\|bash\|zsh` | In script gợi ý khi nhấn Tab: lệnh, tên profile đã lưu, email, on/off và ngôn ngữ (xem bên dưới) |
| `toa --help`, `toa help <lệnh>`, `toa <lệnh> -h` | Xem hướng dẫn chung hoặc của từng lệnh |
| `toa -v`, `toa version` | Xem phiên bản |

Bí danh: `list` = `ls`, `whoami` = `current`, `save` = `add`, `remove` = `rm`, `language` = `lang`, `renew` = `refresh`, `upgrade` = `update`, `tag` = `label`, `mv` = `rename`.

Sau khi chuyển tài khoản: mở session Claude Code mới, hoặc chạy **Developer: Reload Window** trong VS Code.

Khi toa hỏi `[y/N]`, có thể trả lời `y` hoặc `c` (có).


### Gợi ý khi nhấn Tab

Thêm một dòng vào file khởi động của shell, rồi mở cửa sổ mới:

| Shell | File | Dòng |
|---|---|---|
| PowerShell | file mà `$PROFILE` chỉ tới (tạo nếu chưa có) | `toa completion powershell \| Out-String \| Invoke-Expression` |
| bash | `~/.bashrc` | `eval "$(toa completion bash)"` |
| zsh | `~/.zshrc`, sau `compinit` | `source <(toa completion zsh)` |

Sau đó phím Tab gợi ý lệnh, tên profile đã lưu (`toa use r<Tab>`), email cho `toa login`, `on`/`off`, ngôn ngữ và các cờ. Script hỏi `toa` mỗi lần nhấn Tab, nên tài khoản thêm sau cũng được gợi ý. Windows PowerShell 5.1 không gợi ý khi mới gõ `-` hoặc `--` cho chương trình ngoài; hãy gõ thêm chữ đầu của cờ (`--j<Tab>`), hoặc dùng PowerShell 7.

## Ngôn ngữ

toa có tiếng Anh và tiếng Việt, chọn ngôn ngữ theo thứ tự:

1. Biến môi trường `TOA_LANG` (`en` hoặc `vi`), dùng cho một lần chạy hoặc một máy.
2. Lựa chọn đã lưu bằng `toa lang vi` hoặc `toa lang en` (lưu trong `~/.toa/config.json`).
3. Ngôn ngữ hệ thống. Trên Windows, toa dùng tiếng Việt khi ngôn ngữ hiển thị **hoặc** định dạng vùng (Region) là tiếng Việt; trên macOS và Linux, toa đọc `LC_ALL`, `LC_MESSAGES` và `LANG`.
4. Tiếng Anh.

Chạy `toa lang` để xem ngôn ngữ đang dùng và nguồn của nó, `toa lang auto` để quay lại theo hệ thống.

## Cách hoạt động

- Đăng nhập của Claude Code gồm file `~/.claude/.credentials.json` (token) và khóa `oauthAccount` trong `~/.claude.json` (email, tổ chức). Nếu đặt `CLAUDE_CONFIG_DIR`, cả hai nằm trong thư mục đó.
- Trên macOS, Claude Code lưu token trong Keychain đăng nhập, ở mục `Claude Code-credentials` (nếu đặt `CLAUDE_CONFIG_DIR`, tên mục có thêm 8 ký tự hex đầu của SHA-256 đường dẫn đó). toa đọc và ghi mục này bằng `/usr/bin/security`, truyền token qua đầu vào chuẩn nên token không hiện trong danh sách tiến trình. Khi Keychain bị khóa, ví dụ qua SSH, Claude Code và toa dùng `.credentials.json` thay thế.
- Trên Windows, token toa lưu trong `~/.toa/profiles/<tên>/credentials.json` được mã hóa bằng DPAPI (`CryptProtectData`, gắn với toa bằng một khóa phụ): chỉ tài khoản Windows của bạn trên máy này giải mã được, nên bản chép `~/.toa` sang máy khác hay sang người dùng khác là vô dụng. File vẫn là JSON, dạng `{"sealed":"dpapi","data":"..."}`.
- Trên macOS, token được mã hóa bằng AES-256-GCM với một khóa ngẫu nhiên toa cất trong Keychain đăng nhập, là mục `Toa saved logins` (`{"sealed":"keychain","data":"..."}`): khóa đó chỉ nằm trên máy Mac này, nên không có nó thì bản chép `~/.toa` là vô dụng. toa tạo khóa ở lần đầu lưu một đăng nhập, qua `/usr/bin/security` với khóa đưa vào từ đầu vào chuẩn, và không bao giờ thay khóa, nên hai tiến trình toa chạy cùng lúc vẫn dùng chung một khóa. Xóa mục đó thì các đăng nhập đã lưu không đọc được nữa; hãy đăng nhập lại. Khi Keychain đang khóa, chẳng hạn qua SSH, toa lưu đăng nhập ở dạng thường như các bản cũ rồi mã hóa sau; còn đọc đăng nhập đã lưu thì báo lỗi kèm lời nhắc chạy `security unlock-keychain`. Nếu gia hạn nền (chạy bằng cron) không truy cập được Keychain, nó ghi lại trong `~/.toa/renew.log` và lần chạy `toa`, `toa ls` hay `toa use` kế tiếp sẽ gia hạn thay.
- Trên cả hai hệ điều hành, đăng nhập do bản toa cũ lưu được mã hóa ở lần đầu toa đọc tới, dưới khóa của profile, nên không bao giờ đè lên một lần gia hạn đang chạy cùng lúc. toa chỉ giải mã token để đưa cho Claude Code khi chuyển tài khoản. Bản toa cũ không đọc được đăng nhập đã mã hóa, nên đừng quay về bản trước 1.19.0 trên Windows, hay trước 1.21.0 trên macOS. `toa doctor` cho biết đăng nhập đã lưu có được mã hóa không và chỉ ra những đăng nhập không mở được, chẳng hạn `~/.toa` chép từ máy khác, mà `toa ls` sẽ bỏ qua; hãy đăng nhập lại các tài khoản đó.
- `toa add` chép cả hai vào `~/.toa/profiles/<tên>/`.
- `toa <tên>` trước tiên lưu token đang dùng về profile của nó (Claude Code tự làm mới token, nên bản lưu phải luôn được cập nhật), rồi ghi profile được chọn vào. Chỉ khóa `oauthAccount` của `.claude.json` bị thay, mọi khóa khác giữ nguyên. Mọi file được ghi an toàn (ghi file tạm rồi đổi tên).
- Lần đầu sử dụng, đăng nhập gốc được sao lưu vào `~/.toa/backup/`.
- `toa login` và `toa logout` gọi `claude auth login` và `claude auth logout` của Claude Code CLI (cần có lệnh `claude` trong `PATH`). Kiểm tra đúng tài khoản trên trình duyệt trước khi bấm **Authorize**; nếu claude.ai đang đăng nhập tài khoản khác, hãy mở link trong cửa sổ ẩn danh.
- Mức dùng trong `toa ls` lấy từ số liệu Claude Code lưu sẵn trong `.claude.json` cho tài khoản đang đăng nhập; toa không gửi yêu cầu mạng nào để lấy số liệu này. Mỗi tài khoản giữ số liệu lần cuối, nên tài khoản lâu không dùng sẽ hiện số cũ (thẻ ghi rõ thời điểm cập nhật), và khung đã qua giờ đặt lại hiện 0%.
- Claude Code chỉ gia hạn token của tài khoản đang dùng. Để các tài khoản đã lưu không bị đăng xuất, toa tự gia hạn token của chúng: khi bạn chạy `toa`, `toa ls` hoặc `toa use`, mọi tài khoản đã lưu (trừ tài khoản đang dùng) có access token sắp hết hạn trong vòng một giờ sẽ được gia hạn bằng đúng yêu cầu OAuth mà Claude Code dùng (`platform.claude.com/v1/oauth/token`); `toa refresh` gia hạn tất cả ngay khi cần. toa không bao giờ gia hạn tài khoản đang dùng, vì đổi token của nó sẽ làm Claude Code đang chạy bị đăng xuất. Token bị server từ chối sẽ được đánh dấu, thẻ của nó nhắc chạy `toa login <email>`, và các lần liệt kê sau không thử lại nữa. Mỗi profile có một file khóa để hai tiến trình toa không gia hạn cùng một token, và `toa use` cũng như `toa run` chờ lần gia hạn đang chạy xong rồi mới đưa token cho Claude Code, vì lần gia hạn đó xoay vòng token. Khi đã cầm khóa, lần gia hạn kiểm tra lại xem tài khoản có vừa trở thành tài khoản đang dùng hoặc vừa được mở bằng `toa run` không. Đặt `TOA_NO_REFRESH=1` để tắt gia hạn.
- Gia hạn nền chạy `toa refresh --background` theo lịch, để các tài khoản ít khi chuyển sang vẫn giữ đăng nhập. Nó được bật mà không cần hỏi: khi cài đặt, khi `toa update`, và với người đã cập nhật bằng bản toa cũ, ở lần chạy `toa`, `toa ls` hoặc `toa use` đầu tiên của bản đã cài. Việc bật chỉ diễn ra một lần; `toa schedule off` tắt hẳn (lựa chọn được lưu trong `~/.toa/config.json`), và `toa schedule on` bật lại. Trên Windows, lệnh tạo tác vụ Task Scheduler `Toa - Renew Saved Logins`, chạy mỗi ngày và mười phút sau khi bạn đăng nhập Windows, qua `conhost --headless` nên không hiện cửa sổ; lần chạy bị lỡ khi máy tắt sẽ được chạy bù ngay khi máy bật. Trên macOS, lệnh thêm LaunchAgent `~/Library/LaunchAgents/app.toaswitch.toa.renew.plist`, chạy lúc 00:17 và 12:17, chạy bù ngay khi máy Mac thức dậy nếu đã ngủ qua giờ đó, và chạy khi bạn đăng nhập; nó chạy trong phiên làm việc của bạn, nơi mở được Keychain đang giữ khóa của các đăng nhập đã lưu. toa 1.21 trở về trước dùng một dòng crontab ở đây, vốn không mở được Keychain: lần chạy `toa` kế tiếp sẽ thay nó bằng LaunchAgent (macOS có thể hỏi một lần để cho terminal sửa crontab; nếu bạn từ chối, dòng đó vẫn còn nhưng không làm gì). Trên Linux, lệnh thêm systemd user timer `toa-renew.timer` (kèm `toa-renew.service`, trong `~/.config/systemd/user`), chạy lúc 00:17 và 12:17 và chạy bù ngay khi máy bật nếu đã lỡ giờ; khi bạn đăng xuất, systemd của người dùng dừng lại (trừ khi bật lingering) và timer sẽ chạy bù ở lần đăng nhập sau. Nếu máy không có systemd, như WSL chưa bật systemd hay container, lệnh thêm một dòng crontab chạy mỗi 12 giờ, đánh dấu `# toa: renew saved logins`; các dòng crontab khác giữ nguyên. Dòng crontab của toa 1.21 trở về trước sẽ được thay bằng timer ở lần chạy `toa` kế tiếp. Tất cả đều chạy dưới tài khoản của bạn, không cần quyền quản trị. Lần chạy nền gia hạn đúng những tài khoản mà `toa ls` gia hạn, không in gì ra, ghi kết quả vào `~/.toa/renew.json` (`toa schedule` và `toa doctor` đọc file này) và ghi lỗi vào `~/.toa/renew.log`. `toa schedule off` và `toa uninstall` gỡ nó đi.
- Biểu tượng khay (Windows) hiện logo toa cạnh đồng hồ; Windows 11 ban đầu để biểu tượng mới dưới mũi tên ^, bạn có thể kéo nó ra thanh tác vụ. Tooltip của nó là dòng trạng thái: tài khoản đang dùng, mức dùng phiên và tuần, và số đăng nhập cần làm lại. Bấm vào sẽ mở menu các tài khoản đã lưu, tài khoản đang dùng có dấu tích, kèm mức dùng: chọn một tài khoản sẽ chạy `toa use` và báo kết quả bằng thông báo; tài khoản bị từ chối thì mở console để đăng nhập lại. Menu còn mở được menu toa trong console, bật hoặc tắt việc tự chạy cùng Windows, và đóng biểu tượng. Nó chỉ đọc file, không hỏi server, nên không dùng mạng và gần như không tốn bộ nhớ. Nó được bật mà không cần hỏi, giống gia hạn nền: khi cài đặt, khi `toa update` (lệnh này cũng khởi động lại biểu tượng đang chạy bằng bản mới), và một lần ở lần chạy `toa`, `toa ls` hoặc `toa use` đầu tiên của bản đã cài. Đóng từ menu thì nó tắt đến lần đăng nhập sau, hoặc đến khi bạn mở **Toa** trong Start menu hay chạy `toa`, lúc đó nó hiện lại; `toa tray off` tắt hẳn và `toa tray on` bật lại. Nó tự chạy khi đăng nhập nhờ giá trị `Toa` trong `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, qua `conhost --headless` nên không hiện cửa sổ. `toa uninstall` đóng nó và xóa giá trị đó.
- Khi lần chạy nền gặp một đăng nhập bị server từ chối, toa hiện một thông báo trên màn hình, ghi rõ tài khoản và lệnh `toa login` cần chạy: toast của Windows đứng tên "Toa", thông báo của macOS, hoặc `notify-send` trên Linux (cron có thể không truy cập được phiên desktop). Trên Windows, thông báo bấm được: nó mở link `toaswitch://login/<profile>`, mà toa đăng ký cho người dùng hiện tại (trong `HKCU\Software\Classes\toaswitch`) để mở một terminal hỏi xác nhận, đăng nhập lại tài khoản qua trình duyệt rồi chuyển về tài khoản đang dùng. Nhiều tài khoản bị từ chối cùng lúc thì bấm vào sẽ mở menu (`toaswitch://open`). Trang web bất kỳ cũng mở được link kiểu này, nên toa chỉ chấp nhận đúng hai dạng đó, chỉ đăng nhập cho profile đã lưu, và luôn hỏi trước. Đăng nhập đã bị từ chối sẽ không được thử lại, nên thông báo không lặp lại. Đặt `TOA_NO_NOTIFY=1` để tắt; trên Windows cũng tắt được trong Settings > System > Notifications > Toa.
- `toa run <tên>` mở `claude` (hoặc lệnh sau `--`) với `CLAUDE_CONFIG_DIR` là `~/.toa/run/<UUID tài khoản>`, để tài khoản đó chạy cùng lúc với tài khoản đang dùng mà không phải chuyển. Mỗi lần mở, `settings.json`, `CLAUDE.md` và MCP server của người dùng (`mcpServers` trong `.claude.json`) được chép từ thư mục Claude Code chính, còn `skills`, `commands`, `agents`, `plugins`, `hooks` và `output-styles` được liên kết tới đó (junction trên Windows, không cần quyền quản trị; symbolic link ở hệ khác); lần mở đầu tiên còn chép `.claude.json` (bỏ phần tài khoản) để Claude Code không bắt làm lại bước thiết lập ban đầu. Đăng nhập, lịch sử phiên và trạng thái từng project là của riêng tài khoản. Không ghi tên thì toa đọc từ đầu tiên trong file `.toa` gần nhất ở thư mục hiện tại hoặc thư mục cha, để mỗi dự án tự chọn tài khoản. Hai tiến trình Claude Code dùng chung một đăng nhập sẽ làm refresh token của nhau mất hiệu lực, nên toa từ chối `toa run` tài khoản đang dùng, `toa run` lần hai cùng một tài khoản, và `toa use` một tài khoản đang mở bằng `toa run` (một file đánh dấu chứa pid của toa cho biết điều này; file do terminal đã đóng để lại sẽ được dùng lại). Việc gia hạn bỏ qua tài khoản đang mở bằng `toa run`; khi phiên kết thúc, và mỗi lần chạy `toa`, `toa ls` hay lần chạy nền, token mà Claude Code đã gia hạn trong thư mục run được lưu lại vào profile nếu mới hơn. toa trả về đúng mã thoát của lệnh.
- `toa statusline on` đặt `statusLine` trong `settings.json` của Claude Code (trong `~/.claude`, hoặc trong `CLAUDE_CONFIG_DIR`) trỏ tới bản toa đã cài, giữ nguyên mọi thiết lập khác. Lệnh này không bao giờ thay thanh trạng thái do công cụ khác cài, và `toa statusline off` chỉ gỡ của chính nó. Sau đó Claude Code chạy `toa statusline` trong lúc bạn làm việc và truyền mức dùng 5 giờ và tuần theo thời gian thực qua đầu vào chuẩn; lệnh chỉ đọc file nên chạy rất nhanh. Dòng trạng thái cũng cảnh báo khi đăng nhập còn dưới 7 ngày, khi tài khoản chưa được lưu, và khi có tài khoản đã lưu cần đăng nhập lại.
- `toa update` đọc `/download/latest.json` trên trang web (`TOA_UPDATE_URL` để đổi địa chỉ), tải bản dành cho hệ điều hành và CPU này, đối chiếu kích thước và SHA-256 với file đó rồi cài như `toa install`. `toa` và `toa ls` kiểm tra bản mới tối đa một lần mỗi ngày, chờ tối đa 2 giây, và in một dòng khi có bản mới; đặt `TOA_NO_UPDATE_CHECK=1` để tắt. Bản dev không bao giờ bị nhắc cập nhật.
- Với gói Pro hay Max, Claude ghi nhận giống nhau dù công ty hay cá nhân trả tiền: đều là một tổ chức một người mang tên email. Vì vậy toa hiện các tài khoản này là **Gói cá nhân**, và chỉ hiện tên tổ chức với tài khoản Team hoặc Enterprise. Dùng `toa label` để đánh dấu tài khoản nào thuộc công ty nào; nhãn lưu trong `label.txt` cạnh profile, nên gia hạn hay đồng bộ token không làm mất nhãn.
- Không cần `toa logout` trước `toa login`. Đăng xuất có thể thu hồi token của tài khoản, nên `toa logout` xóa luôn profile của nó; chỉ dùng khi muốn bỏ hẳn tài khoản khỏi máy.

## Giới hạn

- Bản macOS chưa được Apple công chứng: hãy cài bằng lệnh `install.sh`, hoặc gỡ dấu chặn như ở phần [Cài đặt](#macos-và-linux-thủ-công).
- Trên macOS, nếu đường dẫn `CLAUDE_CONFIG_DIR` có chữ có dấu, toa có thể tìm sai mục Keychain (Claude Code chuẩn hóa đường dẫn về Unicode NFC trước, toa thì không).
- Trên Linux, token đã lưu là file thường, được bảo vệ giống file `.credentials.json` gốc. Trên Windows và macOS token được mã hóa, nhưng các đăng nhập mà chính Claude Code dùng (`~/.claude/.credentials.json`, và bản `toa run` đưa cho nó trong `~/.toa/run`) vẫn ở dạng thường vì Claude Code cần đọc chúng; bản sao một lần trong `~/.toa/backup` cũng vậy, để có thể khôi phục bằng tay.
- File chạy chưa được ký số, nên Windows SmartScreen sẽ cảnh báo ở lần chạy đầu (xem [Cài đặt](#windows)).
- Gia hạn sẽ đổi refresh token, nên nếu cùng tài khoản đó đang đăng nhập bằng cùng token đã lưu trên máy khác thì bản ở máy kia sẽ hết dùng được. Endpoint gia hạn không phải API có tài liệu và có thể thay đổi; khi đó việc gia hạn sẽ thất bại trong im lặng và tài khoản hoạt động như trước.
- Session Claude Code đang chạy vẫn giữ token cũ trong bộ nhớ và có thể ghi lại khi làm mới, vì vậy hãy mở session mới sau khi chuyển tài khoản.

## Phát triển

Hướng dẫn build, cấu trúc mã nguồn, quy ước code và cách thêm bản dịch nằm trong [README.md](README.md#development) (tiếng Anh).

## Giấy phép

Phát hành theo [giấy phép MIT](../../LICENSE) © 2026 TH Technology. Bạn được dùng, sửa và phân phối lại toa, kể cả cho mục đích thương mại, miễn là giữ nguyên thông báo bản quyền và giấy phép. Phần mềm được cung cấp nguyên trạng, không kèm bảo hành.
