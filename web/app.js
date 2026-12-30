(() => {
  const I18N = {
    en: {
      "nav.story": "story",
      "nav.demo": "demo",
      "nav.arch": "architecture",
      "nav.archShort": "arch",
      "nav.keys": "keys",
      "hero.meta": "zero-token watchdog · read-only detective · single go binary",
      "hero.title1": "Catch Docker crashes",
      "hero.title2": "before your users do.",
      "hero.sub": "Attach vigil beside your editor. It watches live Docker Compose logs at zero token cost, investigates root cause with 5 read-only tools, and hands you a ready-to-paste Fix Prompt on one keypress.",
      "hero.copy": "copy",
      "hero.ctaPrimary": "Scroll the Story",
      "hero.ctaSecondary": "Watch 30s Walkthrough",
      "tui.hint": "Interactive cockpit — click incidents, press j/k, /, p, or y to copy real Fix Prompt.",
      "tui.badge": "Obsidian Minimal · 2-panel live view",
      "tui.watching": "watching",
      "tui.incidents": "INCIDENTS",
      "tui.stream": "STREAM  live",
      "tui.filterPh": "/ filter...",
      "tui.btnFull": "[y] copy full",
      "tui.btnCompact": "[Y] compact",
      "tui.btnPreview": "[p] preview",
      "tui.btnFollowUp": "[?] follow-up",
      "tui.kSelect": "select",
      "tui.kCopy": "copy full",
      "tui.kCompact": "compact",
      "tui.kPreview": "preview",
      "tui.kFollow": "follow-up",
      "tui.kFilter": "filter",
      "tui.readOnly": "100% read-only · secret redaction active",
      "story.eyebrow": "scroll narrative",
      "story.title": "Four quiet steps from crash to <em>fix prompt.</em>",
      "story.lead": "Scroll through how vigil stays completely free during healthy development and wakes up only when something actually breaks.",
      "ch1.title": "Silence costs <em>zero tokens.</em>",
      "ch1.body": "vigil connects straight to the Docker Engine SDK, groups Compose services automatically, strips ANSI escape clutter, and buffers the latest lines in fixed memory. Until a real error hits, no LLM call is ever made.",
      "ch2.title": "Noise collapses into <em>signal.</em>",
      "ch2.body": "Multi-line Python, Node, Go, and JSON stacktraces are assembled cleanly and fingerprinted via SHA-256. Repeated crashes fold into a single ×N row with a 12×10s sparkline, cooldown window, circuit breaker, and .vigilignore rules.",
      "ch3.title": "A detective that <em>cannot break code.</em>",
      "ch3.body": "Instead of guessing from one log line, the bounded 5-step investigator calls 5 strictly read-only tools across your host repo (with WSL2 mount translation), recent git diff, sibling container logs, and live resource stats.",
      "ch4.title": "One key straight into your <em>coding agent.</em>",
      "ch4.body": "Press [y] to copy a redacted Markdown Fix Prompt containing the exact >>> line marker, root cause, git diff hint, surrounding logs, and verification command—ready for Cursor, Claude Code, Antigravity, Codex, or OpenCode.",
      "demo.eyebrow": "in action",
      "demo.title": "Drag the split. <em>Watch the loop.</em>",
      "demo.lead": "Compare raw container noise against a structured vigil diagnosis, or play the interactive 30-second walkthrough from crash to Fix Prompt.",
      "demo.beforeLabel": "BEFORE · RAW DOCKER LOGS",
      "demo.afterLabel": "AFTER · VIGIL ROOT CAUSE & [y] PROMPT",
      "demo.afterDiag": "● DIAGNOSED · 3 READ-ONLY TOOLS · 685 TOKENS",
      "demo.afterHint": "→ Press [y] to paste the full Markdown prompt into Cursor / Claude Code / Codex",
      "player.title": "WALKTHROUGH · LIVE DOCKER COMPOSE SESSION (0:30)",
      "player.toastTitle": "Windows Toast Notification",
      "jump.watch": "0:00 Watch",
      "jump.crash": "0:07 Crash",
      "jump.detective": "0:14 Detective",
      "jump.prompt": "0:22 Prompt",
      "arch.eyebrow": "blueprint",
      "arch.title": "Engineered for <em>daily production work.</em>",
      "arch.lead": "Six sharp subsystems with zero unnecessary dependencies, built in typed Go with full race-detector test coverage across all 11 packages.",
      "bp1.idx": "01 · NOISE CONTROL",
      "bp1.title": "Storm Protection",
      "bp1.body": "SHA-256 deduplication, 60s cooldown, 5/min LLM circuit breaker, .vigilignore rules, and live 12×10s sparklines stop crash loops from burning quota.",
      "bp2.idx": "02 · PRIVACY",
      "bp2.title": "Security by Default",
      "bp2.body": "Scrubs API keys, JWTs, Bearer tokens, URL passwords, and PEM blocks before LLM calls or clipboard copies. Symlink and .env reads are strictly denied.",
      "bp2.showRaw": "show raw sample",
      "bp2.applyScrub": "apply redact.Scrub()",
      "bp3.idx": "03 · TELEMETRY",
      "bp3.title": "CPU / RAM & OOM Guard",
      "bp3.body": "Streams live container resource metrics alongside logs and raises early-warning incidents before the kernel kills your container at 90% / 95% memory.",
      "bp4.idx": "04 · PROVIDERS",
      "bp4.title": "Bring Any LLM",
      "bp4.body": "Provider-agnostic OpenAI-compatible client. Start free with Gemini AI Studio, run completely offline with Ollama, or plug in OpenAI and OpenRouter.",
      "bp5.idx": "05 · MEMORY",
      "bp5.title": "Session History",
      "bp5.body": "Every diagnosis is persisted as a redacted Markdown report under .vigil/history/ so you never lose a root cause when you close the terminal.",
      "bp6.idx": "06 · NATIVE",
      "bp6.title": "Cross-Platform Go",
      "bp6.body": "Compiles to a fast single binary with Windows WinRT Toast alerts, hidden-window UTF-8 clipboard, WSL2 mount translation, and macOS/Linux support.",
      "keys.eyebrow": "quickstart & controls",
      "keys.title": "Three commands in. <em>Everything on one key.</em>",
      "keys.lead": "Configure your key once globally and run vigil from any project folder. Press any key below on your real keyboard to inspect its action.",
      "qs1.num": "STEP 01",
      "qs2.num": "STEP 02",
      "qs3.num": "STEP 03",
      "qs1.title": "Install Binary",
      "qs2.title": "Set Key Once Globally",
      "qs3.title": "Attach & Watch",
      "foot.top": "Back to top ↑"
    },
    tr: {
      "nav.story": "hikâye",
      "nav.demo": "demo",
      "nav.arch": "mimari",
      "nav.archShort": "mimari",
      "nav.keys": "tuşlar",
      "hero.meta": "sıfır token bekçi · salt-okunur dedektif · tek go ikili dosyası",
      "hero.title1": "Docker çökmelerini",
      "hero.title2": "kullanıcılarından önce yakala.",
      "hero.sub": "vigil'i editörünün yanındaki terminalde aç. Canlı Docker Compose loglarını sıfır token maliyetiyle izler, 5 salt-okunur araçla kök nedeni bulur ve tek tuşla yapay zekâya yapıştırılabilir Fix Prompt kopyalar.",
      "hero.copy": "kopyala",
      "hero.ctaPrimary": "Hikâyeyi Kaydır",
      "hero.ctaSecondary": "30sn Demoyu İzle",
      "tui.hint": "İnteraktif kokpit — hatalara tıkla, klavyeden j/k, /, p veya y ile gerçek Fix Prompt kopyala.",
      "tui.badge": "Obsidian Minimal · 2 panelli canlı görünüm",
      "tui.watching": "izliyor",
      "tui.incidents": "HATALAR",
      "tui.stream": "AKIŞ  canlı",
      "tui.filterPh": "/ filtrele...",
      "tui.btnFull": "[y] tam kopyala",
      "tui.btnCompact": "[Y] kısa",
      "tui.btnPreview": "[p] önizle",
      "tui.btnFollowUp": "[?] ek soru",
      "tui.kSelect": "seç",
      "tui.kCopy": "tam kopyala",
      "tui.kCompact": "kısa",
      "tui.kPreview": "önizle",
      "tui.kFollow": "ek soru",
      "tui.kFilter": "filtrele",
      "tui.readOnly": "%100 salt-okunur · gizli anahtar maskeleme aktif",
      "story.eyebrow": "kayıtlı anlatım",
      "story.title": "Çökmeden <em>çözüm prompt'una</em> dört sessiz adım.",
      "story.lead": "Aşağı kaydırdıkça vigil'in sağlıklı çalışırken nasıl sıfır maliyetle beklediğini ve hata anında nasıl dedektife dönüştüğünü gör.",
      "ch1.title": "Sessizlik <em>sıfır token</em> harcar.",
      "ch1.body": "vigil doğrudan Docker Engine SDK ile bağlanır, Compose servislerini otomatik gruplar, ANSI renk çöplerini temizler ve sabit bellekte tutar. Gerçek bir hata düşene kadar hiçbir LLM çağrısı yapılmaz.",
      "ch2.title": "Gürültü tek bir <em>sinyale</em> iner.",
      "ch2.body": "Çok satırlı Python, Node, Go ve JSON stacktrace'leri toplanır ve SHA-256 ile parmak izi çıkarılır. Tekrarlayan hatalar ×N satırında birleşir; sparkline, cooldown, circuit breaker ve .vigilignore devreye girer.",
      "ch3.title": "Koda dokunamayan <em>salt-okunur dedektif.</em>",
      "ch3.body": "Tek satıra bakıp tahmin yürütmek yerine 5 adımlı dedektif; proje kaynak kodunu (WSL2 mount çevirisiyle), son git diff'i, kardeş container loglarını ve canlı CPU/RAM durumunu salt-okunur inceler.",
      "ch4.title": "Tek tuşla doğrudan <em>kodlama ajanına.</em>",
      "ch4.body": "[y] tuşuyla >>> satır vurgusu, kök neden, git diff ipucu, bağlam logları ve doğrulama komutunu içeren maskelenmiş Markdown Fix Prompt'u Cursor, Claude Code, Antigravity veya Codex'e yapıştır.",
      "demo.eyebrow": "canlı aksiyon",
      "demo.title": "Ayracı sürükle. <em>Döngüyü izle.</em>",
      "demo.lead": "Ham Docker log gürültüsünü yapılandırılmış vigil teşhisiyle karşılaştır veya çökmeden Fix Prompt'a giden 30 saniyelik demoyu oynat.",
      "demo.beforeLabel": "ÖNCE · HAM DOCKER LOGLARI",
      "demo.afterLabel": "SONRA · VIGIL KÖK NEDEN & [y] PROMPT",
      "demo.afterDiag": "● TEŞHİS EDİLDİ · 3 SALT-OKUNUR ARAÇ · 685 TOKEN",
      "demo.afterHint": "→ [y] ile tam Markdown prompt'u Cursor / Claude Code / Codex'e yapıştır",
      "player.title": "DEMO · CANLI DOCKER COMPOSE OTURUMU (0:30)",
      "player.toastTitle": "Windows Toast Bildirimi",
      "jump.watch": "0:00 İzleme",
      "jump.crash": "0:07 Çökme",
      "jump.detective": "0:14 Dedektif",
      "jump.prompt": "0:22 Prompt",
      "arch.eyebrow": "mimari plan",
      "arch.title": "Günlük <em>üretim ortamı</em> için tasarlandı.",
      "arch.lead": "Gereksiz bağımlılık içermeyen 6 keskin alt sistem. 11 paketin tamamında yarış-durumu (-race) testleriyle doğrulanmış tipli Go mimarisi.",
      "bp1.idx": "01 · GÜRÜLTÜ KONTROLÜ",
      "bp1.title": "Fırtına Koruması",
      "bp1.body": "SHA-256 tekilleştirme, 60sn cooldown, dakikada 5 LLM limiti, .vigilignore kuralları ve canlı 12×10sn sparkline ile kota dostu çalışır.",
      "bp2.idx": "02 · GİZLİLİK",
      "bp2.title": "Varsayılan Güvenlik",
      "bp2.body": "API key, JWT, Bearer token, URL şifreleri ve PEM bloklarını LLM'den ve panodan önce maskeler. Symlink kaçışı ve .env okumaları engellenir.",
      "bp2.showRaw": "ham örneği göster",
      "bp2.applyScrub": "redact.Scrub() uygula",
      "bp3.idx": "03 · TELEMETRİ",
      "bp3.title": "CPU / RAM & OOM Koruması",
      "bp3.body": "Container kaynak metriklerini canlı izler ve bellek %90 / %95 eşiğine ulaştığında çekirdek container'ı kapatmadan erken uyarı üretir.",
      "bp4.idx": "04 · SAĞLAYICILAR",
      "bp4.title": "İstediğin LLM'i Bağla",
      "bp4.body": "OpenAI-uyumlu sağlayıcı bağımsız istemci. Gemini AI Studio ile ücretsiz başla, Ollama ile tamamen çevrimdışı çalış veya OpenAI/OpenRouter bağla.",
      "bp5.idx": "05 · HAFIZA",
      "bp5.title": "Oturum Geçmişi",
      "bp5.body": "Her teşhis .vigil/history/ altına maskelenmiş Markdown raporu olarak kaydedilir; terminali kapatsan da kök neden kaybolmaz.",
      "bp6.idx": "06 · YEREL İKİLİ",
      "bp6.title": "Çapraz Platform Go",
      "bp6.body": "Windows WinRT Toast bildirimi, penceresiz UTF-8 pano kopyalama, WSL2 mount çevirisi ve macOS/Linux desteğiyle tek hızlı ikili dosya.",
      "keys.eyebrow": "hızlı kurulum & kontrol",
      "keys.title": "Üç komutla kur. <em>Her şey tek tuşta.</em>",
      "keys.lead": "API anahtarını global dosyaya bir kez yaz ve herhangi bir proje klasöründen vigil çalıştır. Aşağıdaki tuşlara kendi klavyenden basarak işlevlerini dene.",
      "qs1.num": "ADIM 01",
      "qs2.num": "ADIM 02",
      "qs3.num": "ADIM 03",
      "qs1.title": "İkili Dosyayı Kur",
      "qs2.title": "Anahtarı Global Kaydet",
      "qs3.title": "Bağlan & İzle",
      "foot.top": "Yukarı çık ↑"
    }
  };

  const INCIDENTS = [
    {
      id: "api",
      svc: "api",
      sev: "error",
      dot: "sev-crimson",
      count: "×4",
      time: "10:02",
      spark: "·····▃·▃▃▃██",
      headline: "TypeError: Cannot read properties of undefined",
      loc: "…/app/src/orders.ts:42",
      meta: "3 tools · 685 tok",
      summary: "calculateTotal() crashes when cart.promo is undefined on /checkout.",
      root: "checkoutHandler() passes req.body.cart straight to calculateTotal() after a recent refactor in git_diff removed the empty-cart guard.",
      code: [
        ["40", "const subtotal = cart.items.reduce((s, i) => s + i.price, 0)", false],
        ["41", "const shipping = subtotal > 500 ? 0 : 39", false],
        [">>>", "const finalTotal = subtotal + shipping - cart.promo.discount", true],
        ["43", "return Math.max(0, finalTotal)", false]
      ],
      fix: "Use cart.promo?.discount ?? 0 at src/orders.ts:42 and return HTTP 400 when cart is empty in checkout.ts:19.",
      verify: "npm test -- orders.spec.ts",
      fullPrompt: `# Fix Docker Runtime Error (detected by vigil)

- **Service:** \`api\`
- **Severity:** \`ERROR\`
- **Occurrences:** ×4 [SPIKE]
- **Location:** \`src/orders.ts:42\`
- **Related files:** \`src/routes/checkout.ts:19\`

## Root Cause
checkoutHandler() passes req.body.cart straight to calculateTotal() after a recent refactor in git_diff removed the empty-cart guard.

## Code Context (src/orders.ts)
  41 | const shipping = subtotal > 500 ? 0 : 39
>>> 42 | const finalTotal = subtotal + shipping - cart.promo.discount
  43 | return Math.max(0, finalTotal)

## Fix & Verification Instructions
1. Guard optional promo access with \`cart.promo?.discount ?? 0\`.
2. Return HTTP 400 for missing cart in \`src/routes/checkout.ts:19\`.
3. Run: \`npm test -- orders.spec.ts\``,
      compactPrompt: `Fix api ERROR (×4) at src/orders.ts:42: TypeError reading 'discount'.\nRoot cause: recent refactor removed empty-cart guard in checkout.ts:19.\nFix: use cart.promo?.discount ?? 0 and validate req.body.cart.\nVerify: npm test -- orders.spec.ts`
    },
    {
      id: "postgres",
      svc: "postgres",
      sev: "fatal",
      dot: "sev-amber",
      count: "×1",
      time: "09:59",
      spark: "·········▂▅█",
      headline: "remaining connection slots are reserved for superuser",
      loc: "…/src/db/pool.ts:14",
      stateText: "· analyzing",
      stateClass: "inc-state-amber",
      meta: "investigating…",
      summary: "Connection pool exhausted under concurrent checkout bursts.",
      root: "Detective is inspecting src/db/pool.ts and sibling api logs to verify whether connections leak on early return paths.",
      code: [
        ["12", "export const pool = new Pool({", false],
        ["13", "  connectionString: process.env.DATABASE_URL,", false],
        [">>>", "  max: 20, // verify idleTimeoutMillis", true],
        ["15", "})", false]
      ],
      fix: "Pending tool confirmation (calling docker_logs on api & worker).",
      verify: "docker compose logs postgres --tail=50",
      fullPrompt: `# Fix Docker FATAL Error (detected by vigil)\n- **Service:** \`postgres\`\n- **Location:** \`src/db/pool.ts:14\`\n- **Headline:** remaining connection slots are reserved for superuser`,
      compactPrompt: `Fix postgres FATAL at src/db/pool.ts:14: remaining connection slots are reserved for superuser.`
    },
    {
      id: "worker",
      svc: "worker",
      sev: "error",
      dot: "sev-crimson",
      count: "×2",
      time: "09:55",
      spark: "··▂··▂······",
      headline: "ETIMEDOUT connecting to smtp.mailtrap.io:587",
      loc: "cooldown active (42s left)",
      stateText: "· cooldown",
      stateClass: "inc-state-dim",
      meta: "deduped · 0 extra tok",
      summary: "Outbound SMTP connection timed out twice inside 60s window.",
      root: "Duplicate signature suppressed by vigil's 60s cooldown gate to preserve API quota while the error persists.",
      code: [
        ["27", "const transporter = nodemailer.createTransport({", false],
        [">>>", "  host: process.env.SMTP_HOST, port: 587,", true],
        ["29", "  connectionTimeout: 5000,", false]
      ],
      fix: "Check outbound firewall/sandbox DNS or retry with exponential backoff.",
      verify: "docker compose exec worker nc -zv smtp.mailtrap.io 587",
      fullPrompt: `# Fix Docker Error (detected by vigil)\n- **Service:** \`worker\`\n- **Headline:** ETIMEDOUT connecting to smtp.mailtrap.io:587`,
      compactPrompt: `Fix worker ETIMEDOUT to smtp.mailtrap.io:587; verify DNS/firewall and add retry backoff.`
    }
  ];

  const KEYS = [
    { k: "y", lbl: "copy full", en: ["Copy Full AI Fix Prompt", "Copies a redacted Markdown bundle with root cause, highlighted code snippet, git diff hint, context logs, and verification command.", "Cursor · Claude Code · Antigravity · Codex · OpenCode"], tr: ["Tam AI Fix Prompt Kopyala", "Kök neden, vurgulanan kod parçası, git diff ipucu, bağlam logları ve doğrulama komutunu içeren maskelenmiş Markdown paketini kopyalar.", "Cursor · Claude Code · Antigravity · Codex · OpenCode"] },
    { k: "Y", lbl: "compact", en: ["Copy Compact Prompt", "Copies a crisp 4-line summary prompt when you already have the file open in your editor.", "Shift+y → 4-line minimal prompt"], tr: ["Kısa Prompt Kopyala", "Dosya zaten editörde açıksa 4 satırlık özet çözüm prompt'unu panoya alır.", "Shift+y → 4 satırlık özet prompt"] },
    { k: "p", lbl: "preview", en: ["Toggle Prompt Preview", "Opens the full scrollable AI Fix Prompt inside the right panel with clean word-boundary wrapping.", "↑/↓ scroll · Esc close"], tr: ["Prompt Önizlemeyi Aç", "Tam AI Fix Prompt'u sağ panelde kelime sınırlarından temiz kırılmış şekilde kaydırılabilir açar.", "↑/↓ kaydır · Esc kapat"] },
    { k: "?", lbl: "follow-up", en: ["Ask Follow-Up Question", "Opens an inline prompt to ask deeper questions about the selected incident using the same context.", "Example: Could this affect guest checkout?"], tr: ["Ek Soru Sor", "Seçili hata hakkında aynı bağlamı kullanarak anında ek soru sormanı sağlar.", "Örnek: Bu misafir sepetini de etkiler mi?"] },
    { k: "/", lbl: "filter", en: ["Live Incident Filter", "Filters incidents by service, error headline, or source file path in real time.", "Esc clears active filter"], tr: ["Canlı Hata Filtresi", "Hataları servis adı, mesaj veya dosya yoluna göre anlık olarak filtreler.", "Esc aktif filtreyi temizler"] },
    { k: "i", lbl: "ignore", en: ["Ignore Signature", "Writes the selected error fingerprint to .vigilignore so noisy dev warnings stay silent across restarts.", "Supports sig:, re:, and substring rules"], tr: ["İmzayı Yoksay", "Seçili hata parmak izini .vigilignore dosyasına ekler; gürültülü uyarılar kalıcı olarak susar.", "sig:, re: ve düz metin kuralları desteklenir"] },
    { k: "h", lbl: "history", en: ["Scan Last 5 Minutes", "Pulls the last 5 minutes of container logs when you attached vigil after a crash already happened.", "vigil history --src . lists saved reports"], tr: ["Son 5 Dakikayı Tara", "vigil'i hata olduktan sonra açtıysan son 5 dakikalık logları geriye dönük tarar.", "vigil history --src . kayıtlı raporları listeler"] },
    { k: "a", lbl: "re-run", en: ["Force Re-Analyze", "Bypasses the 60s cooldown and circuit breaker to run a fresh AI investigation on the selected error.", "Useful after toggling env or source files"], tr: ["Yeniden Analiz Et", "60sn cooldown ve limiti atlayarak seçili hata üzerinde taze bir AI incelemesi başlatır.", "Kod veya ayar değiştirdikten sonra faydalı"] },
    { k: "R", lbl: "restart", en: ["Restart Container", "Prompts y/n confirmation, then cleanly restarts the selected service container via Docker SDK.", "Shift+r → safe y/n confirm"], tr: ["Container Yeniden Başlat", "y/n onayı aldıktan sonra seçili servis container'ını Docker SDK ile temizce yeniden başlatır.", "Shift+r → güvenli y/n onayı"] },
    { k: "c", lbl: "switch", en: ["Switch Target", "Cancels the current log stream immediately via CloseOnCancel and returns to the Compose picker.", "Zero leaked goroutines or stale state"], tr: ["Hedef Değiştir", "CloseOnCancel ile mevcut log akışını anında keser ve Compose seçim ekranına döner.", "Sıfır sızıntı · oturum yalıtımlı"] },
    { k: "m", lbl: "mute", en: ["Mute Notifications", "Toggles desktop Toast notifications and terminal bell without stopping live log watching.", "Visual status stays active in TUI"], tr: ["Bildirimleri Sustur", "Canlı log izlemeyi durdurmadan masaüstü Toast ve terminal zilini açıp kapatır.", "TUI içinde görsel durum devam eder"] },
    { k: "q", lbl: "quit", en: ["Clean Exit", "Stops all watchers gracefully and returns you to your shell. Reports stay safe under .vigil/history/.", "Ctrl+C supported everywhere"], tr: ["Temiz Çıkış", "Tüm izleyicileri güvenli biçimde durdurur. Raporlar .vigil/history/ altında saklı kalır.", "Her ekranda Ctrl+C desteklenir"] }
  ];

  const INSTALL_CMDS = {
    go: "go install github.com/DuranGZR/Vigil/cmd/vigil@latest",
    win: "git clone https://github.com/DuranGZR/Vigil && cd Vigil && go build -o bin\\vigil.exe ./cmd/vigil",
    src: "git clone https://github.com/DuranGZR/Vigil && cd Vigil && make build"
  };

  const PROVIDER_SNIPPETS = {
    gemini: "VIGIL_MODEL=gemini-2.5-flash\nGEMINI_API_KEY=AIza...",
    ollama: "VIGIL_BASE_URL=http://localhost:11434/v1\nVIGIL_MODEL=qwen2.5-coder:3b\n# keyless local mode",
    openai: "VIGIL_BASE_URL=https://api.openai.com/v1\nVIGIL_MODEL=gpt-4o-mini\nVIGIL_API_KEY=sk-...",
    openrouter: "VIGIL_BASE_URL=https://openrouter.ai/api/v1\nVIGIL_MODEL=anthropic/claude-3.5-sonnet\nVIGIL_API_KEY=sk-or-..."
  };

  const WALKTHROUGH_PHASES = [
    { at: 0, phase: { en: "00:00 · ATTACH", tr: "00:00 · BAĞLAN" }, en: "Start vigil in a side terminal and attach directly to your Compose project without touching your containers.", tr: "Yan terminalde vigil'i başlat ve container'lara dokunmadan doğrudan Compose projenle bağlan." },
    { at: 7, phase: { en: "00:07 · CRASH", tr: "00:07 · ÇÖKME" }, en: "A real TypeError hits api stdout. vigil assembles the multi-line stacktrace and fires a fail-open Windows Toast.", tr: "api servisinde gerçek bir TypeError oluşur. vigil çok satırlı stacktrace'i toplar ve Windows Toast bildirimi atar." },
    { at: 14, phase: { en: "00:14 · DETECTIVE", tr: "00:14 · DEDEKTİF" }, en: "Cooldown deduplicates 4 repeats into ×4 [SPIKE], then read-only tools inspect orders.ts, git_diff, and postgres logs.", tr: "Tekrarlayan 4 hata ×4 [SPIKE] olur; salt-okunur araçlar orders.ts, git_diff ve postgres loglarını inceler." },
    { at: 22, phase: { en: "00:22 · EXPORT [y]", tr: "00:22 · ÇIKTI [y]" }, en: "Root cause is isolated in 2.4s. Press [y] to copy the complete Markdown Fix Prompt straight into your coding agent.", tr: "Kök neden 2.4 saniyede çıkarılır. [y] ile tam Markdown Fix Prompt'u doğrudan kodlama ajanına yapıştır." }
  ];

  let lang = localStorage.getItem("vigil-lang") || "en";
  let selectedId = "api";
  let previewOpen = false;
  let followUpOpen = false;
  let filterQuery = "";
  let currentStep = 0;

  // ---------- i18n ----------
  function applyLang(next) {
    lang = next === "tr" ? "tr" : "en";
    localStorage.setItem("vigil-lang", lang);
    document.documentElement.lang = lang;
    const dict = I18N[lang];
    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const key = el.getAttribute("data-i18n");
      if (dict[key]) el.textContent = dict[key];
    });
    document.querySelectorAll("[data-i18n-html]").forEach((el) => {
      const key = el.getAttribute("data-i18n-html");
      if (dict[key]) el.innerHTML = dict[key];
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      const key = el.getAttribute("data-i18n-placeholder");
      if (dict[key]) el.setAttribute("placeholder", dict[key]);
    });
    document.querySelectorAll(".lang-switch button").forEach((b) => {
      b.classList.toggle("active", b.dataset.lang === lang);
    });
    stageLabel.textContent = stageLabels[lang][currentStep];
    renderCockpit();
    renderKeyDetail(activeKey);
    updateWalkthroughCaption(playerTime);
    updateRedactToggleText();
  }

  document.querySelectorAll(".lang-switch button").forEach((b) => {
    b.addEventListener("click", () => applyLang(b.dataset.lang));
  });
  document.getElementById("footerLangToggle").addEventListener("click", () => {
    applyLang(lang === "en" ? "tr" : "en");
  });

  // ---------- Scroll progress & active nav ----------
  const scrollBar = document.getElementById("scrollBar");
  const navLinks = Array.from(document.querySelectorAll(".nav-links a, .mobile-nav a"));
  let ticking = false;
  function onScroll() {
    if (ticking) return;
    ticking = true;
    requestAnimationFrame(() => {
      const doc = document.documentElement;
      const max = doc.scrollHeight - doc.clientHeight;
      const pct = max > 0 ? Math.min(100, (window.scrollY / max) * 100) : 0;
      scrollBar.style.width = `${pct}%`;

      let activeSec = "";
      ["story", "demo", "architecture", "keys"].forEach((id) => {
        const el = document.getElementById(id);
        if (!el) return;
        const r = el.getBoundingClientRect();
        if (r.top <= 220) activeSec = id;
      });
      navLinks.forEach((a) => a.classList.toggle("active", a.dataset.section === activeSec));
      ticking = false;
    });
  }
  window.addEventListener("scroll", onScroll, { passive: true });
  onScroll();

  // Reveal observer
  const revealObs = new IntersectionObserver((entries) => {
    entries.forEach((e) => {
      if (e.isIntersecting) {
        e.target.classList.add("in");
        revealObs.unobserve(e.target);
      }
    });
  }, { threshold: 0.12 });
  document.querySelectorAll(".reveal").forEach((el) => revealObs.observe(el));

  // ---------- Install bar ----------
  const installCmd = document.getElementById("installCmd");
  const copyInstallBtn = document.getElementById("copyInstallBtn");
  document.querySelectorAll(".install-tabs button").forEach((b) => {
    b.addEventListener("click", () => {
      document.querySelectorAll(".install-tabs button").forEach((x) => x.classList.remove("active"));
      b.classList.add("active");
      installCmd.textContent = INSTALL_CMDS[b.dataset.install];
    });
  });

  function copyText(text, btn, labelNode) {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).catch(() => {});
    }
    if (btn) {
      btn.classList.add("copied");
      const old = labelNode ? labelNode.textContent : "";
      if (labelNode) labelNode.textContent = lang === "tr" ? "kopyalandı" : "copied";
      setTimeout(() => {
        btn.classList.remove("copied");
        if (labelNode) labelNode.textContent = old;
      }, 1500);
    }
  }
  copyInstallBtn.addEventListener("click", () => {
    copyText(installCmd.textContent, copyInstallBtn, copyInstallBtn.querySelector("span"));
  });

  // ---------- Interactive Hero TUI ----------
  const incContainer = document.getElementById("tuiIncidents");
  const incCount = document.getElementById("incCount");
  const diagBody = document.getElementById("tuiDiagBody");
  const diagTitle = document.getElementById("diagPanelTitle");
  const diagMeta = document.getElementById("diagPanelMeta");
  const tuiFlash = document.getElementById("tuiFlash");
  const tuiFilter = document.getElementById("tuiFilter");
  const btnPreview = document.getElementById("btnPreview");
  const btnFollowUp = document.getElementById("btnFollowUp");
  let flashTimer;

  function flashTUI(msg) {
    tuiFlash.textContent = msg;
    tuiFlash.classList.add("show");
    clearTimeout(flashTimer);
    flashTimer = setTimeout(() => tuiFlash.classList.remove("show"), 2000);
  }

  function filteredIncidents() {
    const q = filterQuery.trim().toLowerCase();
    if (!q) return INCIDENTS;
    return INCIDENTS.filter((i) =>
      i.svc.toLowerCase().includes(q) ||
      i.headline.toLowerCase().includes(q) ||
      i.loc.toLowerCase().includes(q)
    );
  }

  function renderCockpit() {
    const list = filteredIncidents();
    incCount.textContent = String(list.length);
    if (list.length > 0 && !list.some((i) => i.id === selectedId)) {
      selectedId = list[0].id;
    }

    incContainer.innerHTML = list.map((inc) => `
      <button type="button" class="inc-item ${inc.id === selectedId ? "active" : ""}" data-inc="${inc.id}">
        <div class="inc-meta">
          <span class="inc-meta-l">
            <span class="sev-dot ${inc.dot}"></span>
            <span class="inc-svc">${inc.svc}</span>
            <span class="inc-sev">${inc.sev}</span>
            <span>${inc.count}</span>
            <span class="inc-sev">${inc.time}</span>
            ${inc.stateText ? `<span class="${inc.stateClass}">${inc.stateText}</span>` : ""}
          </span>
          <span class="inc-spark">${inc.spark}</span>
        </div>
        <div class="inc-headline">${inc.headline}</div>
        <div class="inc-loc">${inc.loc}</div>
      </button>
    `).join("") || `<div style="padding:18px 13px;color:#6b6b76;font-size:11px;">No incidents match "${filterQuery}"</div>`;

    incContainer.querySelectorAll(".inc-item").forEach((el) => {
      el.addEventListener("click", () => {
        selectedId = el.dataset.inc;
        previewOpen = false;
        renderCockpit();
      });
    });

    const cur = INCIDENTS.find((i) => i.id === selectedId) || INCIDENTS[0];
    btnPreview.classList.toggle("active", previewOpen);
    btnFollowUp.classList.toggle("active", followUpOpen);

    if (previewOpen) {
      diagTitle.textContent = lang === "tr" ? "TAM AI FIX PROMPT" : "FULL AI FIX PROMPT";
      diagMeta.textContent = lang === "tr" ? "maskelendi · markdown" : "redacted · markdown";
      diagBody.innerHTML = `<pre class="diag-pre">${escapeHTML(cur.fullPrompt)}</pre>`;
      return;
    }

    diagTitle.textContent = lang === "tr" ? "TEŞHİS" : "DIAGNOSIS";
    diagMeta.textContent = cur.meta;
    const codeRows = cur.code.map(([g, line, hit]) =>
      `<div class="cl ${hit ? "hit" : ""}"><span class="gutter">${g}</span><span>${escapeHTML(line)}</span></div>`
    ).join("");
    const fu = followUpOpen ? `
      <div class="tui-followup">
        <div class="diag-heading" style="margin-top:0;">${lang === "tr" ? "EK SORU" : "FOLLOW-UP"}</div>
        <div class="qa"><strong>${lang === "tr" ? "sen" : "you"}</strong>Could this hit guest checkout?</div>
        <div class="qa"><strong>vigil</strong>Yes — optional chaining at orders.ts:42 fixes both guest and promo-less carts.</div>
      </div>` : "";
    diagBody.innerHTML = `
      <div class="diag-heading">${lang === "tr" ? "ÖZET" : "SUMMARY"}</div>
      <div class="diag-summary">${escapeHTML(cur.summary)}</div>
      <div class="diag-heading">${lang === "tr" ? "KÖK NEDEN" : "ROOT CAUSE"}</div>
      <div class="diag-text">${escapeHTML(cur.root)}</div>
      <div class="diag-heading">${lang === "tr" ? "KOD BAĞLAMI" : "CODE CONTEXT"}</div>
      <div class="diag-code">${codeRows}</div>
      <div class="diag-heading">${lang === "tr" ? "ÖNERİLEN ÇÖZÜM" : "SUGGESTED FIX"}</div>
      <div class="diag-text">${escapeHTML(cur.fix)}</div>
      ${fu}
    `;
  }

  function escapeHTML(s) {
    return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
  }

  tuiFilter.addEventListener("input", () => {
    filterQuery = tuiFilter.value;
    renderCockpit();
  });
  tuiFilter.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      tuiFilter.value = "";
      filterQuery = "";
      tuiFilter.blur();
      renderCockpit();
    }
  });
  document.getElementById("btnCopyFull").addEventListener("click", () => {
    const cur = INCIDENTS.find((i) => i.id === selectedId) || INCIDENTS[0];
    copyText(cur.fullPrompt);
    flashTUI(lang === "tr" ? "✓ tam prompt panoya kopyalandı" : "✓ copied full prompt");
  });
  document.getElementById("btnCopyCompact").addEventListener("click", () => {
    const cur = INCIDENTS.find((i) => i.id === selectedId) || INCIDENTS[0];
    copyText(cur.compactPrompt);
    flashTUI(lang === "tr" ? "✓ kısa prompt kopyalandı" : "✓ copied compact prompt");
  });
  btnPreview.addEventListener("click", () => {
    previewOpen = !previewOpen;
    renderCockpit();
  });
  btnFollowUp.addEventListener("click", () => {
    followUpOpen = !followUpOpen;
    previewOpen = false;
    renderCockpit();
  });
  document.querySelectorAll("[data-tui-action]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const a = btn.dataset.tuiAction;
      if (a === "next") {
        const list = filteredIncidents();
        if (!list.length) return;
        const idx = list.findIndex((i) => i.id === selectedId);
        selectedId = list[(idx + 1) % list.length].id;
        previewOpen = false;
        renderCockpit();
      } else if (a === "copy") {
        document.getElementById("btnCopyFull").click();
      } else if (a === "compact") {
        document.getElementById("btnCopyCompact").click();
      } else if (a === "preview") {
        btnPreview.click();
      } else if (a === "followup") {
        btnFollowUp.click();
      } else if (a === "filter") {
        tuiFilter.focus();
      }
    });
  });
  renderCockpit();

  // ---------- 01 Sticky Scroll Narrative ----------
  const chapters = Array.from(document.querySelectorAll(".chapter"));
  const scenes = Array.from(document.querySelectorAll(".stage-scene"));
  const stagePills = Array.from(document.querySelectorAll("[data-stage-btn]"));
  const storyRailFill = document.getElementById("storyRailFill");
  const stageLabel = document.getElementById("stageLabel");
  const stageLabels = {
    en: [
      "01 / WATCHING · 0 TOKENS",
      "02 / DEDUP & SPARKLINE SPIKE",
      "03 / 5 READ-ONLY TOOLS",
      "04 / COPYABLE FIX PROMPT [y]"
    ],
    tr: [
      "01 / İZLEME · 0 TOKEN",
      "02 / TEKİLLEŞTİRME & SPARKLINE",
      "03 / 5 SALT-OKUNUR ARAÇ",
      "04 / KOPYALANABİLİR PROMPT [y]"
    ]
  };

  function setStep(idx) {
    currentStep = Math.max(0, Math.min(3, idx));
    chapters.forEach((c, i) => c.classList.toggle("active", i === currentStep));
    scenes.forEach((s, i) => s.classList.toggle("active", i === currentStep));
    stagePills.forEach((p, i) => p.classList.toggle("active", i === currentStep));
    storyRailFill.style.height = `${(currentStep + 1) * 25}%`;
    stageLabel.textContent = stageLabels[lang][currentStep];
  }

  chapters.forEach((ch) => {
    ch.addEventListener("click", () => setStep(Number(ch.dataset.step)));
  });
  stagePills.forEach((p) => {
    p.addEventListener("click", () => setStep(Number(p.dataset.stageBtn)));
  });

  const chapterObs = new IntersectionObserver((entries) => {
    entries.forEach((e) => {
      if (e.isIntersecting) setStep(Number(e.target.dataset.step));
    });
  }, { rootMargin: "-38% 0px -42% 0px", threshold: 0.05 });
  chapters.forEach((ch) => chapterObs.observe(ch));

  // ---------- 02 Before / After slider ----------
  const baRange = document.getElementById("baRange");
  const baAfter = document.getElementById("baAfter");
  const baDivider = document.getElementById("baDivider");
  const baHandle = document.getElementById("baHandle");
  function updateBA(val) {
    baAfter.style.clipPath = `inset(0 0 0 ${val}%)`;
    baDivider.style.left = `${val}%`;
    baHandle.style.left = `${val}%`;
  }
  baRange.addEventListener("input", () => updateBA(baRange.value));
  updateBA(50);

  // ---------- 02 Animated 30s Walkthrough Player ----------
  const playerLines = Array.from(document.querySelectorAll("#playerTerminal .pline"));
  const playerToast = document.getElementById("playerToast");
  const playerPhase = document.getElementById("playerPhase");
  const playerCaption = document.getElementById("playerCaption");
  const playerToggle = document.getElementById("playerToggle");
  const playerScrub = document.getElementById("playerScrub");
  const playerFill = document.getElementById("playerFill");
  const playerClock = document.getElementById("playerClock");
  const jumpBtns = Array.from(document.querySelectorAll(".chapter-jumps button"));
  let playerTime = 0;
  let playing = false;
  let playTimer = null;
  let userPaused = false;

  function updateWalkthroughCaption(t) {
    let active = WALKTHROUGH_PHASES[0];
    for (const p of WALKTHROUGH_PHASES) {
      if (t >= p.at) active = p;
    }
    playerPhase.textContent = active.phase[lang];
    playerCaption.textContent = active[lang];
    jumpBtns.forEach((b) => b.classList.toggle("active", Number(b.dataset.jump) === active.at));
  }

  function renderWalkthrough(t) {
    playerTime = Math.max(0, Math.min(30, t));
    playerScrub.value = String(playerTime);
    playerFill.style.width = `${(playerTime / 30) * 100}%`;
    const s = String(Math.floor(playerTime)).padStart(2, "0");
    playerClock.textContent = `00:${s} / 00:30`;
    playerLines.forEach((ln) => ln.classList.toggle("on", playerTime >= Number(ln.dataset.t)));
    playerToast.classList.toggle("on", playerTime >= 8 && playerTime < 26);
    updateWalkthroughCaption(playerTime);
  }

  function startWalkthrough() {
    if (playing) return;
    if (playerTime >= 30) renderWalkthrough(0);
    playing = true;
    playerToggle.textContent = "❚❚";
    playTimer = setInterval(() => {
      if (playerTime >= 30) {
        renderWalkthrough(0);
        return;
      }
      renderWalkthrough(playerTime + 0.2);
    }, 200);
  }

  function stopWalkthrough() {
    playing = false;
    playerToggle.textContent = "▶";
    clearInterval(playTimer);
    playTimer = null;
  }

  playerToggle.addEventListener("click", () => {
    if (playing) {
      userPaused = true;
      stopWalkthrough();
      return;
    }
    userPaused = false;
    startWalkthrough();
  });

  playerScrub.addEventListener("input", () => {
    renderWalkthrough(Number(playerScrub.value));
  });
  jumpBtns.forEach((b) => {
    b.addEventListener("click", () => renderWalkthrough(Number(b.dataset.jump)));
  });
  renderWalkthrough(16);

  // Auto-play walkthrough when scrolled into view unless reduced motion or manually paused.
  const playerFrame = document.querySelector(".player-frame");
  if (playerFrame) {
    const playerObs = new IntersectionObserver((entries) => {
      entries.forEach((e) => {
        if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
        if (e.isIntersecting && !userPaused) {
          startWalkthrough();
        } else if (!e.isIntersecting && playing) {
          stopWalkthrough();
        }
      });
    }, { threshold: 0.35 });
    playerObs.observe(playerFrame);
  }

  // ---------- 03 Blueprint Cell Spotlight & Live Micro-Artifacts ----------
  document.querySelectorAll(".bp-cell").forEach((cell) => {
    cell.addEventListener("pointermove", (e) => {
      const r = cell.getBoundingClientRect();
      cell.style.setProperty("--mx", `${e.clientX - r.left}px`);
      cell.style.setProperty("--my", `${e.clientY - r.top}px`);
    });
  });

  // Live sparkline ticker
  const liveSpark = document.getElementById("liveSpark");
  const sparkFrames = [
    '·····▂·▃▃▃<span class="pk">█</span>',
    '····▂·▃▃▃█<span class="pk">▇</span>',
    '···▂·▃▃▃█▆<span class="pk">▅</span>',
    '··▂·▃▃▃█▆▃<span class="pk">▂</span>',
    '·▂·▃▃▃█▆▃·<span class="pk">▆</span>'
  ];
  let sparkIdx = 0;
  setInterval(() => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    sparkIdx = (sparkIdx + 1) % sparkFrames.length;
    liveSpark.innerHTML = sparkFrames[sparkIdx];
  }, 1600);

  // Redaction toggle
  let showRaw = false;
  const redactSample = document.getElementById("redactSample");
  const redactToggle = document.getElementById("redactToggle");
  function updateRedactToggleText() {
    if (showRaw) {
      redactSample.innerHTML = 'Authorization: Bearer <span style="color:#fb7185;">eyJhbGciOiJIUz…fake</span>';
      redactToggle.textContent = I18N[lang]["bp2.applyScrub"];
    } else {
      redactSample.innerHTML = 'Authorization: Bearer <span class="redact-badge">[REDACTED]</span>';
      redactToggle.textContent = I18N[lang]["bp2.showRaw"];
    }
  }
  redactToggle.addEventListener("click", () => {
    showRaw = !showRaw;
    updateRedactToggleText();
  });

  // Animated OOM bar cycle
  const oomFill = document.getElementById("oomFill");
  const oomPct = document.getElementById("oomPct");
  const oomStatus = document.getElementById("oomStatus");
  const oomStates = [
    { pct: 62, high: false, txt: "healthy · cpu 18.3% · pids 14" },
    { pct: 78, high: false, txt: "rising · cpu 34.1% · pids 19" },
    { pct: 93, high: true, txt: "WARN OOM risk ≥ 90% · alert sent" }
  ];
  let oomIdx = 0;
  setInterval(() => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    oomIdx = (oomIdx + 1) % oomStates.length;
    const st = oomStates[oomIdx];
    oomFill.style.width = `${st.pct}%`;
    oomFill.classList.toggle("high", st.high);
    oomPct.textContent = `${st.pct}%`;
    oomStatus.textContent = st.txt;
    oomStatus.style.color = st.high ? "#fb7185" : "#a1a1aa";
  }, 2800);

  // Provider tabs
  const provSnippet = document.getElementById("provSnippet");
  document.querySelectorAll("#provTabs button").forEach((b) => {
    b.addEventListener("click", () => {
      document.querySelectorAll("#provTabs button").forEach((x) => x.classList.remove("active"));
      b.classList.add("active");
      provSnippet.textContent = PROVIDER_SNIPPETS[b.dataset.prov];
    });
  });

  // ---------- 04 Interactive Keyboard Map ----------
  const kbGrid = document.getElementById("kbGrid");
  const kbKey = document.getElementById("kbKey");
  const kbTitle = document.getElementById("kbTitle");
  const kbDesc = document.getElementById("kbDesc");
  const kbEx = document.getElementById("kbEx");
  let activeKey = "y";

  function renderKeyBoard() {
    kbGrid.innerHTML = KEYS.map((item) => `
      <button type="button" class="keycap ${item.k === activeKey ? "active" : ""}" data-k="${item.k}">
        <span class="k">${item.k}</span>
        <span class="lbl">${item.lbl}</span>
      </button>
    `).join("");
    kbGrid.querySelectorAll(".keycap").forEach((btn) => {
      const k = btn.dataset.k;
      btn.addEventListener("click", () => renderKeyDetail(k));
      btn.addEventListener("mouseenter", () => renderKeyDetail(k));
    });
  }

  function renderKeyDetail(k) {
    const item = KEYS.find((x) => x.k === k) || KEYS[0];
    activeKey = item.k;
    const copy = item[lang];
    kbKey.textContent = item.k;
    kbTitle.textContent = copy[0];
    kbDesc.textContent = copy[1];
    kbEx.textContent = copy[2];
    kbGrid.querySelectorAll(".keycap").forEach((btn) => {
      btn.classList.toggle("active", btn.dataset.k === activeKey);
    });
  }
  renderKeyBoard();

  // Quickstart step copy buttons
  document.querySelectorAll(".qs-copy").forEach((btn) => {
    btn.addEventListener("click", () => {
      const target = document.getElementById(btn.dataset.copyTarget);
      if (target) copyText(target.textContent, btn, btn.querySelector("span"));
    });
  });

  // Global contextual keyboard listener: controls Hero TUI when visible, or Keycap Map when in #keys
  const heroCockpit = document.getElementById("heroCockpit");
  window.addEventListener("keydown", (e) => {
    const tag = (e.target && e.target.tagName) || "";
    if (tag === "INPUT" || tag === "TEXTAREA" || e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key === "C") {
      copyInstallBtn.click();
      return;
    }
    if (e.key === "g" || e.key === "G") {
      document.getElementById("githubNavBtn").focus();
      return;
    }

    const r = heroCockpit ? heroCockpit.getBoundingClientRect() : null;
    const cockpitInView = r && r.top < window.innerHeight * 0.8 && r.bottom > 120;
    if (cockpitInView) {
      const list = filteredIncidents();
      if (e.key === "j" && list.length) {
        const idx = list.findIndex((i) => i.id === selectedId);
        selectedId = list[(idx + 1) % list.length].id;
        previewOpen = false;
        renderCockpit();
        return;
      }
      if (e.key === "k" && list.length) {
        const idx = list.findIndex((i) => i.id === selectedId);
        selectedId = list[(idx - 1 + list.length) % list.length].id;
        previewOpen = false;
        renderCockpit();
        return;
      }
      if (e.key === "/") {
        e.preventDefault();
        tuiFilter.focus();
        return;
      }
      if (e.key === "y") {
        document.getElementById("btnCopyFull").click();
        return;
      }
      if (e.key === "Y") {
        document.getElementById("btnCopyCompact").click();
        return;
      }
      if (e.key === "p") {
        btnPreview.click();
        return;
      }
      if (e.key === "?") {
        btnFollowUp.click();
        return;
      }
    }

    if (KEYS.some((x) => x.k === e.key)) {
      renderKeyDetail(e.key);
    }
  });

  // Initial language (?lang=tr override supported) & direct section query/hash support
  const params = new URLSearchParams(window.location.search);
  const urlLang = params.get("lang");
  applyLang(urlLang === "tr" || urlLang === "en" ? urlLang : lang);
  const jumpSec = params.get("section") || window.location.hash.replace(/^#/, "");
  if (jumpSec && jumpSec !== "top") {
    const target = document.getElementById(jumpSec);
    if (target) {
      document.querySelectorAll(".reveal").forEach((el) => el.classList.add("in"));
      if (jumpSec === "story") setStep(2);
      setTimeout(() => target.scrollIntoView({ behavior: "instant" }), 60);
    }
  }
})();
