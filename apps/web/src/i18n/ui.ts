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

export interface Content {
  meta: { title: string; description: string };
  nav: { features: string; howItWorks: string; download: string; faq: string };
  hero: {
    eyebrow: string;
    title: string;
    lead: string;
    download: string;
    other: string;
    requirement: string;
  };
  terminalCaption: string;
  video: { heading: string; lead: string; label: string };
  features: { heading: string; items: Item[] };
  steps: { heading: string; items: Item[] };
  commands: { heading: string; rows: [command: string, description: string][] };
  download: {
    heading: string;
    /** Opens the lead: price, or price and license when showSource is true. */
    free: string;
    openSource: string;
    lead: string;
    platforms: Record<string, string>;
    checksums: string;
    version: string;
    terminal: {
      heading: string;
      lead: string;
      windows: string;
      linux: string;
      copy: string;
      copied: string;
      inspect: string;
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
      title: 'toa - switch Claude Code accounts in one command',
      description:
        'toa saves the logins of several Claude accounts and switches Claude Code (CLI and VS Code) between them instantly. One-file install for Windows, macOS and Linux.',
    },
    nav: { features: 'Features', howItWorks: 'How it works', download: 'Download', faq: 'FAQ' },
    hero: {
      eyebrow: 'For Claude Code on Windows, macOS and Linux',
      title: 'Switch Claude accounts in one command',
      lead: 'Work and personal Claude accounts on one machine? toa saves each login and switches Claude Code, in the terminal and in VS Code, in under a second. No more logging out, logging in and waiting for the browser.',
      download: 'Download for Windows',
      other: 'Other platforms',
      requirement: 'Requires Claude Code. No administrator rights needed.',
    },
    terminalCaption: 'Switching accounts with toa',
    video: {
      heading: 'See toa in action',
      lead: 'Fifty seconds, from the problem to switching accounts in one command.',
      label: 'toa introduction video',
    },
    features: {
      heading: 'Built for people with more than one Claude account',
      items: [
        {
          title: 'Instant switching',
          text: 'Run `toa work` and Claude Code uses that account. A unique prefix of the name is enough, or pick from a menu with `toa`.',
        },
        {
          title: 'Logins stay fresh',
          text: 'Claude Code rotates its refresh tokens. toa saves the latest tokens before every switch, so saved accounts keep working.',
        },
        {
          title: 'One-file install',
          text: 'Double-click `toa.exe` and press Enter. No administrator rights, no developer tools, nothing else to download.',
        },
        {
          title: 'Safe by design',
          text: 'Only the account record changes; every other Claude Code setting is kept. Files are written atomically, and the original login is backed up on first use.',
        },
        {
          title: 'Stays on your computer',
          text: 'toa talks to no server of its own. It copies local files and runs the official `claude auth` commands.',
        },
        {
          title: 'English and Tiếng Việt',
          text: 'toa follows your system language. Switch at any time with `toa lang en` or `toa lang vi`.',
        },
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
          text: 'Open Toa from the Start menu, pick the account with the arrow keys and press Enter. Prefer the terminal? Run `toa`.',
        },
      ],
    },
    commands: {
      heading: 'For terminal users',
      rows: [
        ['toa', 'Open the account menu'],
        ['toa alice', 'Switch to the account whose name starts with "alice"'],
        ['toa ls', 'List saved accounts and when their logins expire'],
        ['toa login [email]', 'Log in to a new account and save it'],
        ['toa lang vi', 'Show toa in Vietnamese'],
        ['toa --help', 'See every command'],
      ],
    },
    download: {
      heading: 'Download toa',
      free: 'Free.',
      openSource: 'Free and open source under the MIT License.',
      lead: 'One file, about 3 MB. Windows users: double-click it to install.',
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
      terminal: {
        heading: 'Or install from the terminal',
        lead: 'One command downloads toa, verifies its SHA-256 checksum and installs it. Nothing is installed if the check fails.',
        windows: 'Windows (PowerShell)',
        linux: 'macOS and Linux',
        copy: 'Copy',
        copied: 'Copied',
        inspect: 'Prefer to read the script before running it?',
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
          text: 'toa needs no administrator rights and only changes files in your own user folders. It never sends your logins anywhere: it works with Claude Code\'s own login on your computer and runs the official Claude Code sign-in.',
          source: 'The source code is public on GitHub.',
        },
        {
          title: 'Do I need to restart Claude Code after switching?',
          text: 'Start a new Claude Code session, or run Developer: Reload Window in VS Code. Sessions that are already running keep the previous account until then.',
        },
        {
          title: 'Where are my accounts stored?',
          text: 'In the `.toa` folder in your user profile, protected the same way as Claude Code\'s own login file.',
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
      tagline: 'Switch Claude Code between your Claude accounts in one command.',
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
      title: 'toa - chuyển tài khoản Claude Code chỉ bằng một lệnh',
      description:
        'toa lưu đăng nhập của nhiều tài khoản Claude và chuyển Claude Code (CLI và VS Code) qua lại ngay lập tức. Cài bằng một file cho Windows, macOS và Linux.',
    },
    nav: { features: 'Tính năng', howItWorks: 'Cách dùng', download: 'Tải về', faq: 'Hỏi đáp' },
    hero: {
      eyebrow: 'Dành cho Claude Code trên Windows, macOS và Linux',
      title: 'Chuyển tài khoản Claude chỉ bằng một lệnh',
      lead: 'Dùng cả tài khoản Claude công ty và cá nhân trên một máy? toa lưu đăng nhập của từng tài khoản và chuyển Claude Code, cả trong terminal lẫn VS Code, trong chưa tới một giây. Không còn phải đăng xuất, đăng nhập và chờ trình duyệt.',
      download: 'Tải về cho Windows',
      other: 'Hệ điều hành khác',
      requirement: 'Cần có Claude Code. Không cần quyền quản trị.',
    },
    terminalCaption: 'Chuyển tài khoản bằng toa',
    video: {
      heading: 'Xem toa hoạt động',
      lead: 'Năm mươi giây, từ vấn đề tới việc chuyển tài khoản chỉ bằng một lệnh.',
      label: 'Video giới thiệu toa',
    },
    features: {
      heading: 'Dành cho người dùng nhiều tài khoản Claude',
      items: [
        {
          title: 'Chuyển tức thì',
          text: 'Chạy `toa work` là Claude Code dùng tài khoản đó. Chỉ cần gõ phần đầu tên, hoặc chọn từ menu bằng `toa`.',
        },
        {
          title: 'Đăng nhập luôn còn hạn',
          text: 'Claude Code tự làm mới token. toa lưu token mới nhất trước mỗi lần chuyển, nên tài khoản đã lưu luôn dùng được.',
        },
        {
          title: 'Cài bằng một file',
          text: 'Nhấp đúp `toa.exe` và nhấn Enter. Không cần quyền quản trị, không cần công cụ lập trình, không phải tải thêm gì.',
        },
        {
          title: 'An toàn ngay từ thiết kế',
          text: 'Chỉ thông tin tài khoản thay đổi; mọi cài đặt khác của Claude Code giữ nguyên. File được ghi an toàn, và đăng nhập gốc được sao lưu ở lần dùng đầu.',
        },
        {
          title: 'Dữ liệu ở trên máy bạn',
          text: 'toa không gửi dữ liệu tới máy chủ riêng nào. Nó chỉ chép file trên máy và gọi lệnh `claude auth` chính thức.',
        },
        {
          title: 'Tiếng Việt và English',
          text: 'toa tự theo ngôn ngữ của hệ thống. Đổi bất cứ lúc nào bằng `toa lang vi` hoặc `toa lang en`.',
        },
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
          text: 'Mở Toa trong Start menu, chọn tài khoản bằng phím mũi tên rồi nhấn Enter. Quen dùng terminal? Chạy `toa`.',
        },
      ],
    },
    commands: {
      heading: 'Dành cho người dùng terminal',
      rows: [
        ['toa', 'Mở menu chọn tài khoản'],
        ['toa alice', 'Chuyển sang tài khoản có tên bắt đầu bằng "alice"'],
        ['toa ls', 'Xem các tài khoản đã lưu và ngày hết hạn đăng nhập'],
        ['toa login [email]', 'Đăng nhập tài khoản mới và tự lưu'],
        ['toa lang en', 'Hiển thị toa bằng tiếng Anh'],
        ['toa --help', 'Xem tất cả các lệnh'],
      ],
    },
    download: {
      heading: 'Tải toa',
      free: 'Miễn phí.',
      openSource: 'Miễn phí và mã nguồn mở theo giấy phép MIT.',
      lead: 'Một file, khoảng 3 MB. Trên Windows: nhấp đúp để cài.',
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
      terminal: {
        heading: 'Hoặc cài bằng dòng lệnh',
        lead: 'Một lệnh duy nhất: tải toa, kiểm tra mã SHA-256 rồi cài đặt. Nếu kiểm tra không khớp, không có gì được cài.',
        windows: 'Windows (PowerShell)',
        linux: 'macOS và Linux',
        copy: 'Sao chép',
        copied: 'Đã chép',
        inspect: 'Muốn đọc script trước khi chạy?',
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
          text: 'toa không cần quyền quản trị và chỉ thay đổi file trong thư mục của chính bạn. toa không gửi thông tin đăng nhập đi đâu cả: nó chỉ làm việc với thông tin đăng nhập của Claude Code ngay trên máy bạn và dùng cách đăng nhập chính thức của Claude Code.',
          source: 'Mã nguồn công khai trên GitHub.',
        },
        {
          title: 'Chuyển tài khoản xong có phải khởi động lại Claude Code không?',
          text: 'Hãy mở session Claude Code mới, hoặc chạy Developer: Reload Window trong VS Code. Các session đang chạy vẫn giữ tài khoản cũ cho tới lúc đó.',
        },
        {
          title: 'Tài khoản của tôi được lưu ở đâu?',
          text: 'Trong thư mục `.toa` thuộc thư mục người dùng, được bảo vệ giống file đăng nhập của chính Claude Code.',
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
      tagline: 'Chuyển Claude Code giữa các tài khoản Claude chỉ bằng một lệnh.',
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
