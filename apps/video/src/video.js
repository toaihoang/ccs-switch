// Time-driven animation: seek(t) sets every element's state for time t (ms),
// so a recorder can render exact frames. Opened directly, the page plays in a loop.
(() => {
  const DURATION = 53000;

  const texts = {
    en: {
      tagline: 'Switch Claude Code accounts in one command',
      eyebrow: 'For Claude Code on Windows, macOS and Linux',
      problemTitle: 'More than one Claude account?',
      work: 'Work',
      personal: 'Personal',
      logout: 'Log out',
      login: 'Log in',
      wait: 'Wait for the browser',
      everyTime: 'Every single time.',
      solutionTitle: 'With toa: one command',
      colName: 'Name',
      colEmail: 'Email',
      colPlan: 'Plan',
      colSession: '5h',
      colWeek: 'Week',
      switched: 'Switched to "work" (alice@company.example)',
      underSecond: 'Done in under a second. Works in the terminal and in VS Code.',
      installTitle: 'Install in three steps, no commands needed',
      step1Title: 'Download and open',
      step1Text: 'Double-click toa.exe.',
      step2Title: 'Press Enter, sign in',
      step2Text: 'Add each Claude account in your browser.',
      step3Title: 'Switch any time',
      step3Text: 'Click the Toa icon by the clock, or use the arrow keys.',
      installNote: 'No administrator rights. Developers can install with one command.',
      trayTitle: 'Or one click, right next to the clock',
      session: 'Session',
      weekly: 'Weekly',
      menuOpen: 'Open Toa',
      menuAutostart: 'Start with Windows',
      menuQuit: 'Close the tray icon',
      trayCaption: 'Hover to see your usage. Click to switch.',
      benefitsTitle: 'And toa takes care of the rest',
      b1Title: 'Logins stay fresh',
      b1Text: 'Renewed in the background, even after weeks unused.',
      b2Title: 'Usage at a glance',
      b2Text: '5-hour and weekly usage in toa and in Claude Code.',
      b3Title: 'Two accounts at once',
      b3Text: 'toa run opens another account next to the active one.',
      b4Title: 'Stays on your computer',
      b4Text: 'Encrypted on Windows and macOS, never sent anywhere.',
      ctaLine: 'Download free',
      ctaPlatforms: 'Windows · macOS · Linux',
      legal: 'Independent tool, not affiliated with Anthropic. Claude and Claude Code are trademarks of Anthropic, PBC.  © TH Technology',
    },
    vi: {
      tagline: 'Chuyển tài khoản Claude Code chỉ bằng một lệnh',
      eyebrow: 'Dành cho Claude Code trên Windows, macOS và Linux',
      problemTitle: 'Bạn dùng nhiều tài khoản Claude?',
      work: 'Công ty',
      personal: 'Cá nhân',
      logout: 'Đăng xuất',
      login: 'Đăng nhập',
      wait: 'Chờ trình duyệt',
      everyTime: 'Lần nào cũng vậy.',
      solutionTitle: 'Với toa: chỉ một lệnh',
      colName: 'Tên',
      colEmail: 'Email',
      colPlan: 'Gói',
      colSession: '5 giờ',
      colWeek: 'Tuần',
      switched: 'Đã chuyển sang "work" (alice@company.example)',
      underSecond: 'Xong trong chưa tới một giây. Dùng được cả trong terminal và VS Code.',
      installTitle: 'Cài đặt ba bước, không cần gõ lệnh',
      step1Title: 'Tải về và mở',
      step1Text: 'Nhấp đúp toa.exe.',
      step2Title: 'Nhấn Enter, đăng nhập',
      step2Text: 'Thêm từng tài khoản Claude trên trình duyệt.',
      step3Title: 'Chuyển bất cứ lúc nào',
      step3Text: 'Bấm biểu tượng Toa cạnh đồng hồ, hoặc dùng phím mũi tên.',
      installNote: 'Không cần quyền quản trị. Dev có thể cài bằng một lệnh.',
      trayTitle: 'Hoặc chỉ một cú bấm cạnh đồng hồ',
      session: 'Phiên',
      weekly: 'Tuần',
      menuOpen: 'Mở Toa',
      menuAutostart: 'Tự chạy cùng Windows',
      menuQuit: 'Đóng biểu tượng khay',
      trayCaption: 'Rê chuột để xem mức dùng. Bấm để chuyển.',
      benefitsTitle: 'Và toa lo phần còn lại',
      b1Title: 'Đăng nhập luôn còn hạn',
      b1Text: 'Tự gia hạn ở chế độ nền, kể cả khi nhiều tuần không dùng.',
      b2Title: 'Xem mức dùng ngay',
      b2Text: 'Mức dùng 5 giờ và tuần, trong toa lẫn Claude Code.',
      b3Title: 'Hai tài khoản cùng lúc',
      b3Text: 'toa run mở tài khoản khác song song với tài khoản đang dùng.',
      b4Title: 'Dữ liệu ở trên máy bạn',
      b4Text: 'Được mã hóa trên Windows và macOS, không gửi đi đâu.',
      ctaLine: 'Tải miễn phí',
      ctaPlatforms: 'Windows · macOS · Linux',
      legal: 'Công cụ độc lập, không liên kết với Anthropic. Claude và Claude Code là nhãn hiệu của Anthropic, PBC.  © TH Technology',
    },
  };

  const params = new URLSearchParams(location.search);
  const lang = params.get('lang') === 'vi' ? 'vi' : 'en';
  document.documentElement.lang = lang;
  document.querySelectorAll('[data-t]').forEach((el) => {
    el.textContent = texts[lang][el.dataset.t];
  });

  const clamp = (x) => Math.min(1, Math.max(0, x));
  const easeOut = (p) => 1 - Math.pow(1 - p, 3);
  const OUT_MS = 400;

  const animated = [...document.querySelectorAll('[data-in]')];
  const typed = [...document.querySelectorAll('[data-type]')].map((el) => ({ el, full: el.textContent }));
  const ranged = [...document.querySelectorAll('[data-on]')];
  const spinners = [...document.querySelectorAll('.spinner')];
  // data-moves="t:x,y;t:x,y;..." glides an element (the mouse pointer) between points.
  const moving = [...document.querySelectorAll('[data-moves]')].map((el) => ({
    el,
    keys: el.dataset.moves.split(';').map((k) => {
      const [time, point] = k.split(':');
      const [x, y] = point.split(',').map(Number);
      return { t: Number(time), x, y };
    }),
  }));
  const easeInOut = (p) => (p < 0.5 ? 4 * p ** 3 : 1 - (-2 * p + 2) ** 3 / 2);

  function transformFor(fx, p) {
    switch (fx) {
      case 'fade':
        return 'none';
      case 'scale':
        return `scale(${0.9 + 0.1 * p})`;
      case 'slide-left':
        return `translateX(${(1 - p) * -60}px)`;
      default:
        return `translateY(${(1 - p) * 40}px)`;
    }
  }

  function seek(t) {
    for (const el of animated) {
      const start = Number(el.dataset.in);
      const dur = Number(el.dataset.dur || 600);
      const pin = easeOut(clamp((t - start) / dur));
      const pout = el.dataset.out ? easeOut(clamp((t - Number(el.dataset.out) + OUT_MS) / OUT_MS)) : 0;
      const opacity = pin * (1 - pout);
      el.style.opacity = opacity;
      el.style.visibility = opacity > 0 ? 'visible' : 'hidden';
      el.style.transform = transformFor(el.dataset.fx, pin);
    }

    for (const { el, full } of typed) {
      const start = Number(el.dataset.type);
      const cps = Number(el.dataset.cps || 12);
      const n = Math.max(0, Math.min(full.length, Math.floor(((t - start) / 1000) * cps)));
      el.textContent = full.slice(0, n);
      // Cursor blinks before typing starts and while typing; it hides 500 ms after.
      const typingDone = start + (full.length / cps) * 1000;
      const blinkOn = Math.floor(t / 530) % 2 === 0;
      el.classList.toggle('typing', t < typingDone + 500 && (n < full.length || blinkOn) && t > start - 900);
    }

    for (const el of ranged) {
      const [from, to] = el.dataset.on.split('-').map(Number);
      el.classList.toggle('on', t >= from && t < to);
    }

    for (const { el, keys } of moving) {
      let { x, y } = keys[0];
      for (let i = 1; i < keys.length; i++) {
        const a = keys[i - 1];
        const b = keys[i];
        if (t <= a.t) break;
        const p = easeInOut(clamp((t - a.t) / (b.t - a.t)));
        x = a.x + (b.x - a.x) * p;
        y = a.y + (b.y - a.y) * p;
      }
      el.style.left = `${x}px`;
      el.style.top = `${y}px`;
    }

    for (const el of spinners) {
      el.style.transform = `rotate(${(t * 0.4) % 360}deg)`;
    }
  }

  // Preview: scale the 1920x1080 stage to the window and play in a loop.
  const stage = document.getElementById('stage');
  function fit() {
    const scale = Math.min(innerWidth / 1920, innerHeight / 1080);
    stage.style.transform = `translate(${(innerWidth - 1920 * scale) / 2}px, ${(innerHeight - 1080 * scale) / 2}px) scale(${scale})`;
  }

  const render = params.has('render');
  if (render) {
    seek(0);
  } else {
    fit();
    addEventListener('resize', fit);
    const period = DURATION + 2000;
    let begin = performance.now();
    let cycle = -1;
    let music = null;
    const loop = (now) => {
      const elapsed = now - begin;
      const current = Math.floor(elapsed / period);
      if (music && current !== cycle) {
        const source = music.ctx.createBufferSource();
        source.buffer = music.buffer;
        source.connect(music.ctx.destination);
        source.start(0, (elapsed % period) / 1000);
      }
      cycle = current;
      seek(elapsed % period);
      requestAnimationFrame(loop);
    };
    requestAnimationFrame(loop);

    // Browsers only allow sound after a click, so the music starts on the first one.
    const hint = document.createElement('p');
    hint.textContent = 'Click to restart with music';
    hint.style.cssText = 'position:fixed;left:16px;bottom:12px;margin:0;font:13px system-ui;color:#888';
    document.body.append(hint);
    addEventListener('click', async () => {
      hint.textContent = 'Rendering music…';
      const ctx = new AudioContext();
      const buffer = await window.TOA_MUSIC.render(ctx.sampleRate);
      hint.remove();
      music = { ctx, buffer };
      begin = performance.now();
      cycle = -1;
    }, { once: true });
  }

  window.TOA_VIDEO = { duration: DURATION, seek, ready: document.fonts.ready };
})();
