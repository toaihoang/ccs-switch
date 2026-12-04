export const languages = { en: 'English', vi: 'Tiếng Việt' } as const;

/** Inbox for questions, bug reports and feedback, shown in the footer. */
export const contactEmail = 'toaswitch.app@gmail.com';

/** Copyright holder shown in the footer; must match LICENSE. */
export const copyrightHolder = 'TH Technology';

/** false hides the GitHub links and every mention of the source code and the MIT License. */
export const showSource = false;

/**
 * Cloudflare Web Analytics site token: cookieless page-view counts, loaded only
 * in production builds. It is public by design (it appears in every page), so
 * it may be committed. Empty turns analytics off.
 */
export const webAnalyticsToken = 'a4aac1c750cf46c696fae7761da53b19';

export const repo = {
  url: 'https://github.com/toaihoang/ccs-switch',
  issues: 'https://github.com/toaihoang/ccs-switch/issues',
  license: 'https://github.com/toaihoang/ccs-switch/blob/main/LICENSE',
} as const;

export type Lang = keyof typeof languages;

interface Item {
  title: string;
  text: string;
  /** Appended to text when showSource is true. */
  source?: string;
}

/** Line icons for the features, drawn by components/FeatureIcon.astro. */
export type FeatureIconName = 'switch' | 'tray' | 'renew' | 'usage' | 'two' | 'lock' | 'shield' | 'download' | 'language';

interface CommandGroup {
  heading: string;
  rows: [command: string, description: string][];
}

interface Feature {
  icon: FeatureIconName;
  title: string;
  text: string;
}

export interface Content {
  meta: { title: string; description: string };
  nav: { features: string; howItWorks: string; download: string; faq: string };
  hero: {
    eyebrow: string;
    title: string;
    lead: string;
    download: string;
    /** Above the install command shown to Mac and Linux visitors instead of the download button. */
    installMac: string;
    installLinux: string;
    /** Under that command. */
    unixNote: string;
    /** The other-builds menu; allBuilds is its label on phones, where nothing is preselected. */
    other: string;
    allBuilds: string;
    terminal: string;
    /** Phones and tablets: toa cannot run there, so they are offered to send the link on. */
    mobile: string;
    sendLink: string;
    linkCopied: string;
    requirement: string;
  };
  terminalCaption: string;
  video: { heading: string; lead: string; label: string };
  /** highlights are shown large; items are the shorter list below them. */
  features: { heading: string; highlights: Feature[]; items: Feature[] };
  steps: { heading: string; items: Item[] };
  /** Commands by how often they are needed; more is a closing line with inline `code`. */
  commands: {
    heading: string;
    daily: CommandGroup;
    setup: CommandGroup;
    asNeeded: CommandGroup;
    more: string;
  };
  download: {
    heading: string;
    /** Opens the lead: price, or price and license when showSource is true. */
    free: string;
    openSource: string;
    lead: string;
    platforms: Record<string, string>;
    checksums: string;
    version: string;
    /** Labels the card of the visitor's system. */
    yours: string;
    windowsHint: string;
    windowsCommand: string;
    macHint: string;
    linuxHint: string;
    orFile: string;
    readScripts: string;
    terminal: {
      lead: string;
      copy: string;
      copied: string;
    };
  };
  faq: { heading: string; items: Item[] };
  footer: {
    tagline: string;
    product: string;
    resources: string;
    contact: string;
    contactText: string;
    checksums: string;
    licenseLink: string;
    licensed: string;
    disclaimer: string;
  };
  toTop: string;
  language: string;
  github: { source: string; issues: string; star: string; newTab: string };
  /** Shown to visitors who prefer this language while they read the other one. */
  suggest: { text: string; action: string; dismiss: string };
}

// Inline `code` in texts is rendered as <code>.
export const ui: Record<Lang, Content> = {
  en: {
    meta: {
      title: 'toa - switch Claude Code accounts in a second',
      description:
        'toa saves the logins of several Claude accounts and switches Claude Code (CLI and VS Code) between them instantly, from the terminal or the Windows taskbar. It keeps every saved login fresh and shows each account\'s usage. One-file install for Windows, macOS and Linux.',
    },
    nav: { features: 'Features', howItWorks: 'How it works', download: 'Download', faq: 'FAQ' },
    hero: {
      eyebrow: 'For Claude Code on Windows, macOS and Linux',
      title: 'Switch Claude accounts in a second',
      lead: 'toa saves each Claude login and switches Claude Code, in the terminal and in VS Code, with one click next to the clock or one command. No more logging out and waiting for the browser.',
      download: 'Download for Windows',
      installMac: 'Install on macOS with one command:',
      installLinux: 'Install on Linux with one command:',
      unixNote: 'Picks the right build for your machine',
      other: 'Other builds',
      allBuilds: 'All downloads',
      terminal: 'Install from the terminal',
      mobile: 'toa runs on Windows, macOS and Linux computers.',
      sendLink: 'Send the link to your computer',
      linkCopied: 'Link copied',
      requirement: 'Requires Claude Code. No administrator rights needed.',
    },
    terminalCaption: 'Switching accounts with toa',
    video: {
      heading: 'See toa in action',
      lead: 'Under a minute: from the problem to switching accounts with one command or one click.',
      label: 'toa introduction video',
    },
    features: {
      heading: 'Built for people with more than one Claude account',
      highlights: [
        {
          icon: 'switch',
          title: 'Switch in a second',
          text: 'Run `toa work`, or pick from the menu with the arrow keys. Claude Code in the terminal and in VS Code uses that account.',
        },
        {
          icon: 'tray',
          title: 'One click from the taskbar',
          text: 'On Windows, the Toa icon next to the clock shows the account in use and its usage. Click it and pick another.',
        },
        {
          icon: 'renew',
          title: 'Logins stay signed in',
          text: 'toa renews your other accounts in the background, even after weeks unused, and tells you if one needs a new sign-in.',
        },
      ],
      items: [
        { icon: 'usage', title: 'Usage at a glance', text: '5-hour and weekly usage per account, in `toa ls` and in Claude Code\'s status line.' },
        { icon: 'two', title: 'Two accounts at once', text: '`toa run work` opens a second account next to the active one.' },
        { icon: 'lock', title: 'Encrypted on your computer', text: 'Saved logins are encrypted on Windows and macOS and never sent anywhere.' },
        { icon: 'shield', title: 'Safe by design', text: 'Only the account changes: your settings stay, and the original login is backed up.' },
        { icon: 'download', title: 'One file, easy updates', text: 'No administrator rights. `toa update` installs new versions after checking them.' },
        { icon: 'language', title: 'English and Tiếng Việt', text: 'Follows your system language. Tab completes commands and account names.' },
      ],
    },
    steps: {
      heading: 'Get started in three steps, no commands needed',
      items: [
        {
          title: 'Download and open',
          text: 'Download `toa.exe` and double-click it. If Windows shows "Windows protected your PC", click More info, then Run anyway.',
        },
        {
          title: 'Press Enter and sign in',
          text: 'Press Enter to install. toa then opens your browser so you can sign in to each Claude account you use.',
        },
        {
          title: 'Switch any time',
          text: 'Click the Toa icon next to the clock and pick an account, or open Toa from the Start menu and choose with the arrow keys. Prefer the terminal? Run `toa`.',
        },
      ],
    },
    commands: {
      heading: 'For terminal users',
      daily: {
        heading: 'Every day',
        rows: [
          ['toa', 'Open the menu and choose with the arrow keys'],
          ['toa work', 'Switch to the account "work" at once'],
          ['toa ls', 'See your accounts and their usage'],
        ],
      },
      setup: {
        heading: 'Once, to set up',
        rows: [
          ['toa statusline on', 'Show the account in use and its usage at the bottom of Claude Code'],
          [
            'toa completion powershell | Out-String | Invoke-Expression',
            'Add this line to your PowerShell `$PROFILE` so Tab completes commands and account names. For bash and zsh, see `toa help completion`.',
          ],
        ],
      },
      asNeeded: {
        heading: 'When you need it',
        rows: [
          ['toa login [email]', 'Add a new account'],
          ['toa run work', 'Open a second account next to the active one'],
          ['toa doctor', 'Find setup problems and logins to sign in to again'],
          ['toa update', 'Install the latest version'],
        ],
      },
      more: 'Every command: `toa --help` · JSON for scripts: `toa ls --json`',
    },
    download: {
      heading: 'Download toa',
      free: 'Free.',
      openSource: 'Free and open source under the MIT License.',
      lead: 'One file, about 8 MB.',
      platforms: {
        'windows-amd64': 'Windows (x64)',
        'windows-arm64': 'Windows (ARM64)',
        'darwin-arm64': 'macOS (Apple Silicon)',
        'darwin-amd64': 'macOS (Intel)',
        'linux-amd64': 'Linux (x64)',
        'linux-arm64': 'Linux (ARM64)',
      },
      checksums: 'SHA-256 checksums',
      version: 'Version',
      yours: 'Your computer',
      windowsHint: 'Download it, then double-click the file to install.',
      windowsCommand: 'Or install with PowerShell:',
      macHint: 'Paste this into Terminal. It picks the Apple Silicon or Intel build for you.',
      linuxHint: 'Paste this into a terminal. It picks the x64 or ARM64 build for you.',
      orFile: 'Or download the file:',
      readScripts: 'Read the scripts:',
      terminal: {
        lead: 'The install commands check the SHA-256 checksum and install nothing if it does not match.',
        copy: 'Copy',
        copied: 'Copied',
      },
    },
    faq: {
      heading: 'Frequently asked questions',
      items: [
        {
          title: 'Windows says "Windows protected your PC". Is that normal?',
          text: 'Yes. Windows shows it for any program that is not code-signed. Click More info, then Run anyway. You can verify the file against the published SHA-256 checksums.',
        },
        {
          title: 'Is it safe?',
          text: 'toa needs no administrator rights and only changes files in your own user folders. It never sends your logins anywhere: it works with Claude Code\'s own login on your computer and runs the official Claude Code sign-in. On Windows and macOS, the logins it saves are encrypted so that only you can read them, and only on this computer.',
          source: 'The source code is public on GitHub.',
        },
        {
          title: 'Do I need to restart Claude Code after switching?',
          text: 'Start a new Claude Code session, or run Developer: Reload Window in VS Code. Sessions that are already running keep the previous account until then.',
        },
        {
          title: 'Where are my accounts stored?',
          text: 'In the `.toa` folder in your user profile. On Windows they are encrypted with your Windows account (DPAPI); on macOS, with a key kept in your Keychain. Either way a copy is useless on another computer or to another user. On Linux they are protected the same way as Claude Code\'s own login file.',
        },
        {
          title: 'Will an account I rarely use stop working?',
          text: 'No. Claude Code renews only the account in use, so toa renews the others in the background: every day with Task Scheduler on Windows, every 12 hours with a LaunchAgent on macOS and with a systemd timer (or cron) on Linux. If the server refuses a login, toa shows a notification; on Windows, click it to sign in again.',
        },
        {
          title: 'Where is the Toa icon, and how do I hide it?',
          text: 'Windows 11 first puts new icons under the ^ arrow next to the clock; drag the Toa icon onto the taskbar to keep it in sight. To close it, choose Close the tray icon in its menu: it comes back when you open Toa again. `toa tray off` turns it off for good.',
        },
        {
          title: 'Can I use two accounts at the same time?',
          text: 'Yes. `toa run work` opens Claude Code as that account in the current terminal, while every other window keeps the account in use. Your settings, skills and MCP servers are shared; the login and the session history stay separate.',
        },
        {
          title: 'How do I update toa?',
          text: 'Run `toa update`, or download a newer `toa.exe` and double-click it. toa tells you once a day when a new version is out.',
        },
        {
          title: 'Does it work on macOS?',
          text: 'Yes, on Apple Silicon and Intel Macs. Install it with the terminal command above. toa switches the login that Claude Code keeps in the macOS Keychain; if macOS asks to allow access to "Claude Code-credentials", click Always Allow. If you downloaded the file in a browser, macOS blocks it because it is not notarized: run `chmod +x toa && xattr -d com.apple.quarantine toa` in the download folder first.',
        },
        {
          title: 'How do I uninstall it?',
          text: 'On Windows, open Settings > Apps, find Toa and click Uninstall, like any other app. On macOS and Linux, run `toa uninstall`. Your saved accounts stay until you delete the `.toa` folder.',
        },
      ],
    },
    footer: {
      tagline: 'Switch Claude Code between your Claude accounts in a second.',
      product: 'Product',
      resources: 'Resources',
      contact: 'Contact',
      contactText: 'Questions, bug reports or feedback:',
      checksums: 'SHA-256 checksums',
      licenseLink: 'License (MIT)',
      licensed: 'Released under the MIT License.',
      disclaimer:
        'toa is an independent tool. It is not affiliated with, endorsed by or supported by Anthropic. Claude and Claude Code are trademarks of Anthropic, PBC.',
    },
    toTop: 'Back to top',
    language: 'Language',
    github: {
      source: 'Source code on GitHub',
      issues: 'Report an issue',
      star: 'View on GitHub',
      newTab: '(opens in a new tab)',
    },
    suggest: { text: 'This page is available in English.', action: 'View in English', dismiss: 'Not now' },
  },

  vi: {
    meta: {
      title: 'toa - chuyển tài khoản Claude Code trong một giây',
      description:
        'toa lưu đăng nhập của nhiều tài khoản Claude và chuyển Claude Code (CLI và VS Code) qua lại ngay lập tức, từ terminal hoặc thanh tác vụ Windows. toa giữ mọi đăng nhập đã lưu luôn còn hạn và cho xem mức dùng của từng tài khoản. Cài bằng một file cho Windows, macOS và Linux.',
    },
    nav: { features: 'Tính năng', howItWorks: 'Cách dùng', download: 'Tải về', faq: 'Hỏi đáp' },
    hero: {
      eyebrow: 'Dành cho Claude Code trên Windows, macOS và Linux',
      title: 'Chuyển tài khoản Claude trong một giây',
      lead: 'toa lưu đăng nhập của từng tài khoản Claude và chuyển Claude Code, cả trong terminal lẫn VS Code, chỉ bằng một cú bấm cạnh đồng hồ hoặc một lệnh. Không còn phải đăng xuất và chờ trình duyệt.',
      download: 'Tải về cho Windows',
      installMac: 'Cài cho macOS bằng một lệnh:',
      installLinux: 'Cài cho Linux bằng một lệnh:',
      unixNote: 'Tự chọn đúng bản cho máy của bạn',
      other: 'Bản khác',
      allBuilds: 'Xem các bản tải',
      terminal: 'Cài bằng dòng lệnh',
      mobile: 'toa chạy trên máy tính Windows, macOS và Linux.',
      sendLink: 'Gửi link sang máy tính',
      linkCopied: 'Đã chép link',
      requirement: 'Cần có Claude Code. Không cần quyền quản trị.',
    },
    terminalCaption: 'Chuyển tài khoản bằng toa',
    video: {
      heading: 'Xem toa hoạt động',
      lead: 'Chưa tới một phút: từ vấn đề tới việc chuyển tài khoản bằng một lệnh hoặc một cú bấm.',
      label: 'Video giới thiệu toa',
    },
    features: {
      heading: 'Dành cho người dùng nhiều tài khoản Claude',
      highlights: [
        {
          icon: 'switch',
          title: 'Chuyển trong một giây',
          text: 'Chạy `toa work`, hoặc chọn trong menu bằng phím mũi tên. Claude Code trong terminal và VS Code dùng ngay tài khoản đó.',
        },
        {
          icon: 'tray',
          title: 'Một cú bấm trên thanh tác vụ',
          text: 'Trên Windows, biểu tượng Toa cạnh đồng hồ cho biết tài khoản đang dùng và mức dùng. Bấm vào để chọn tài khoản khác.',
        },
        {
          icon: 'renew',
          title: 'Đăng nhập luôn còn hạn',
          text: 'toa tự gia hạn các tài khoản còn lại ở chế độ nền, kể cả khi nhiều tuần không dùng, và báo khi có tài khoản cần đăng nhập lại.',
        },
      ],
      items: [
        { icon: 'usage', title: 'Xem mức dùng ngay', text: 'Mức dùng 5 giờ và tuần của từng tài khoản, trong `toa ls` và trên thanh trạng thái Claude Code.' },
        { icon: 'two', title: 'Hai tài khoản cùng lúc', text: '`toa run work` mở thêm một tài khoản song song với tài khoản đang dùng.' },
        { icon: 'lock', title: 'Mã hóa trên máy bạn', text: 'Đăng nhập đã lưu được mã hóa trên Windows và macOS, không gửi đi đâu.' },
        { icon: 'shield', title: 'An toàn ngay từ thiết kế', text: 'Chỉ đổi tài khoản: cài đặt của bạn giữ nguyên, đăng nhập gốc được sao lưu.' },
        { icon: 'download', title: 'Một file, cập nhật dễ', text: 'Không cần quyền quản trị. `toa update` kiểm tra rồi mới cài bản mới.' },
        { icon: 'language', title: 'Tiếng Việt và English', text: 'Tự theo ngôn ngữ của hệ thống. Nhấn Tab để gợi ý lệnh và tên tài khoản.' },
      ],
    },
    steps: {
      heading: 'Bắt đầu với ba bước, không cần gõ lệnh',
      items: [
        {
          title: 'Tải về và mở',
          text: 'Tải `toa.exe` rồi nhấp đúp. Nếu Windows hiện "Windows protected your PC", bấm More info, rồi Run anyway.',
        },
        {
          title: 'Nhấn Enter và đăng nhập',
          text: 'Nhấn Enter để cài. Sau đó toa mở trình duyệt để bạn đăng nhập từng tài khoản Claude đang dùng.',
        },
        {
          title: 'Chuyển bất cứ lúc nào',
          text: 'Bấm biểu tượng Toa cạnh đồng hồ rồi chọn tài khoản, hoặc mở Toa trong Start menu và chọn bằng phím mũi tên. Quen dùng terminal? Chạy `toa`.',
        },
      ],
    },
    commands: {
      heading: 'Dành cho người dùng terminal',
      daily: {
        heading: 'Hằng ngày',
        rows: [
          ['toa', 'Mở menu, chọn bằng phím mũi tên'],
          ['toa work', 'Chuyển ngay sang tài khoản "work"'],
          ['toa ls', 'Xem các tài khoản và mức dùng'],
        ],
      },
      setup: {
        heading: 'Cài một lần',
        rows: [
          ['toa statusline on', 'Hiện tài khoản đang dùng và mức dùng ở cuối màn hình Claude Code'],
          [
            'toa completion powershell | Out-String | Invoke-Expression',
            'Thêm dòng này vào `$PROFILE` của PowerShell để phím Tab gợi ý lệnh và tên tài khoản. Với bash và zsh, xem `toa help completion`.',
          ],
        ],
      },
      asNeeded: {
        heading: 'Khi cần',
        rows: [
          ['toa login [email]', 'Thêm tài khoản mới'],
          ['toa run work', 'Mở tài khoản thứ hai song song với tài khoản đang dùng'],
          ['toa doctor', 'Tìm lỗi cài đặt và tài khoản cần đăng nhập lại'],
          ['toa update', 'Cài phiên bản mới nhất'],
        ],
      },
      more: 'Mọi lệnh: `toa --help` · JSON cho script: `toa ls --json`',
    },
    download: {
      heading: 'Tải toa',
      free: 'Miễn phí.',
      openSource: 'Miễn phí và mã nguồn mở theo giấy phép MIT.',
      lead: 'Một file, khoảng 8 MB.',
      platforms: {
        'windows-amd64': 'Windows (x64)',
        'windows-arm64': 'Windows (ARM64)',
        'darwin-arm64': 'macOS (Apple Silicon)',
        'darwin-amd64': 'macOS (Intel)',
        'linux-amd64': 'Linux (x64)',
        'linux-arm64': 'Linux (ARM64)',
      },
      checksums: 'Mã kiểm tra SHA-256',
      version: 'Phiên bản',
      yours: 'Máy của bạn',
      windowsHint: 'Tải về rồi nhấp đúp vào file để cài.',
      windowsCommand: 'Hoặc cài bằng PowerShell:',
      macHint: 'Dán lệnh này vào Terminal. Lệnh tự chọn bản Apple Silicon hoặc Intel.',
      linuxHint: 'Dán lệnh này vào terminal. Lệnh tự chọn bản x64 hoặc ARM64.',
      orFile: 'Hoặc tải file:',
      readScripts: 'Đọc script:',
      terminal: {
        lead: 'Lệnh cài tự kiểm tra mã SHA-256 và không cài gì nếu mã không khớp.',
        copy: 'Sao chép',
        copied: 'Đã chép',
      },
    },
    faq: {
      heading: 'Câu hỏi thường gặp',
      items: [
        {
          title: 'Windows báo "Windows protected your PC". Có sao không?',
          text: 'Không sao. Windows hiện thông báo này với mọi chương trình chưa được ký số. Bấm More info, rồi Run anyway. Bạn có thể đối chiếu file với mã kiểm tra SHA-256 được công bố.',
        },
        {
          title: 'Có an toàn không?',
          text: 'toa không cần quyền quản trị và chỉ thay đổi file trong thư mục của chính bạn. toa không gửi thông tin đăng nhập đi đâu cả: nó chỉ làm việc với thông tin đăng nhập của Claude Code ngay trên máy bạn và dùng cách đăng nhập chính thức của Claude Code. Trên Windows và macOS, đăng nhập toa lưu được mã hóa để chỉ bạn đọc được, và chỉ trên máy này.',
          source: 'Mã nguồn công khai trên GitHub.',
        },
        {
          title: 'Chuyển tài khoản xong có phải khởi động lại Claude Code không?',
          text: 'Hãy mở session Claude Code mới, hoặc chạy Developer: Reload Window trong VS Code. Các session đang chạy vẫn giữ tài khoản cũ cho tới lúc đó.',
        },
        {
          title: 'Tài khoản của tôi được lưu ở đâu?',
          text: 'Trong thư mục `.toa` thuộc thư mục người dùng. Trên Windows, chúng được mã hóa bằng tài khoản Windows của bạn (DPAPI); trên macOS, bằng một khóa cất trong Keychain. Nhờ vậy bản sao chép sang máy khác hay người dùng khác đều không dùng được. Trên Linux, chúng được bảo vệ giống file đăng nhập của chính Claude Code.',
        },
        {
          title: 'Tài khoản lâu không dùng có bị hết hạn không?',
          text: 'Không. Claude Code chỉ gia hạn tài khoản đang dùng, nên toa tự gia hạn các tài khoản còn lại ở chế độ nền: mỗi ngày bằng Task Scheduler trên Windows, 12 giờ một lần bằng LaunchAgent trên macOS và bằng systemd timer (hoặc cron) trên Linux. Nếu máy chủ từ chối một đăng nhập, toa hiện thông báo; trên Windows, bấm vào thông báo để đăng nhập lại.',
        },
        {
          title: 'Biểu tượng Toa ở đâu, và ẩn nó thế nào?',
          text: 'Windows 11 thường để biểu tượng mới dưới mũi tên ^ cạnh đồng hồ; kéo biểu tượng Toa ra thanh tác vụ để luôn thấy nó. Muốn đóng, chọn Đóng biểu tượng khay trong menu của nó: biểu tượng sẽ hiện lại khi bạn mở Toa. `toa tray off` tắt hẳn.',
        },
        {
          title: 'Có dùng hai tài khoản cùng lúc được không?',
          text: 'Được. `toa run work` mở Claude Code bằng tài khoản đó trong terminal hiện tại, còn mọi cửa sổ khác vẫn giữ tài khoản đang dùng. Cài đặt, skill và MCP server được dùng chung; đăng nhập và lịch sử session thì riêng.',
        },
        {
          title: 'Cập nhật toa thế nào?',
          text: 'Chạy `toa update`, hoặc tải `toa.exe` mới hơn rồi nhấp đúp. Mỗi ngày toa kiểm tra một lần và báo cho bạn khi có phiên bản mới.',
        },
        {
          title: 'Có chạy trên macOS không?',
          text: 'Có, trên cả Mac Apple Silicon và Intel. Hãy cài bằng lệnh terminal ở trên. toa chuyển thông tin đăng nhập mà Claude Code lưu trong Keychain của macOS; nếu macOS hỏi quyền truy cập "Claude Code-credentials", bấm Always Allow. Nếu bạn tải file bằng trình duyệt, macOS sẽ chặn vì file chưa được Apple công chứng (notarize): hãy chạy `chmod +x toa && xattr -d com.apple.quarantine toa` trong thư mục tải về trước.',
        },
        {
          title: 'Gỡ cài đặt thế nào?',
          text: 'Trên Windows, vào Settings > Apps, tìm Toa và bấm Uninstall như mọi ứng dụng khác. Trên macOS và Linux, chạy `toa uninstall`. Các tài khoản đã lưu vẫn còn cho tới khi bạn xóa thư mục `.toa`.',
        },
      ],
    },
    footer: {
      tagline: 'Chuyển Claude Code giữa các tài khoản Claude trong một giây.',
      product: 'Sản phẩm',
      resources: 'Tài nguyên',
      contact: 'Liên hệ',
      contactText: 'Câu hỏi, báo lỗi hoặc góp ý:',
      checksums: 'Mã kiểm tra SHA-256',
      licenseLink: 'Giấy phép (MIT)',
      licensed: 'Phát hành theo giấy phép MIT.',
      disclaimer:
        'toa là công cụ độc lập, không liên kết, không được bảo trợ hay hỗ trợ bởi Anthropic. Claude và Claude Code là nhãn hiệu của Anthropic, PBC.',
    },
    toTop: 'Lên đầu trang',
    language: 'Ngôn ngữ',
    github: {
      source: 'Mã nguồn trên GitHub',
      issues: 'Báo lỗi',
      star: 'Xem trên GitHub',
      newTab: '(mở trong tab mới)',
    },
    suggest: { text: 'Trang này có phiên bản tiếng Việt.', action: 'Xem bằng tiếng Việt', dismiss: 'Để sau' },
  },
};

const escapes: Record<string, string> = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };

/** Escapes text and turns `code` spans into <code> elements. */
export function inlineCode(text: string): string {
  return text
    .replace(/[&<>"']/g, (c) => escapes[c] ?? c)
    .replace(/`([^`]+)`/g, '<code>$1</code>');
}

/** Returns the URL of the home page in lang. */
export function homePath(lang: Lang): string {
  return lang === 'en' ? '/' : `/${lang}/`;
}
