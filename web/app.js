(() => {
  const I18N = {
    en: {
      "page.title": "vigil — Live Docker Log Watchdog & Read-Only AI Detective",
      "nav.story": "story",
      "nav.demo": "demo",
      "nav.arch": "architecture",
      "nav.archShort": "arch",
      "nav.keys": "keys",
      "hero.title1": "Stop reading Docker logs.",
      "hero.title2": "See the root cause.",
      "hero.sub": "Zero-token Docker log watchdog. Press [y] to copy a root-cause Fix Prompt.",
      "hero.copy": "copy",
      "hero.ctaPrimary": "Scroll the Story",
      "hero.ctaSecondary": "Watch 30s Walkthrough",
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
      "tui.readOnly": "read-only AI tools · secret redaction active",
      "story.eyebrow": "scroll narrative",
      "story.title": "Four quiet steps from crash to <em>fix prompt.</em>",
      "ch1.idx": "01 / 04 — WATCH",
      "ch1.title": "Silence costs <em>zero tokens.</em>",
      "ch1.body": "No LLM call runs until a real error hits your logs.",
      "ch2.idx": "02 / 04 — DETECT & DEDUP",
      "ch2.title": "Noise collapses into <em>signal.</em>",
      "ch2.body": "Repeated crashes fold into ×N rows with sparkline storm guards.",
      "ch3.idx": "03 / 04 — INVESTIGATE",
      "ch3.title": "A detective that <em>cannot break code.</em>",
      "ch3.body": "5 read-only tools inspect code, git diff, sibling logs, and container state.",
      "ch4.idx": "04 / 04 — EXPORT",
      "ch4.title": "One key straight into your <em>coding agent.</em>",
      "ch4.body": "[y] copies a redacted Markdown Fix Prompt for any coding agent.",
      "sc0.k1": "LLM Tokens",
      "sc0.k2": "Ring Buffer",
      "sc0.k3": "Read-Only AI",
      "sc3.k1": "Full Bundle",
      "sc3.k2": "4-Line Compact",
      "sc3.k3": "Auto History",
      "demo.eyebrow": "in action",
      "demo.title": "Drag the split. <em>Watch the loop.</em>",
      "demo.tabFlow": "Live Video",
      "demo.tabCompare": "Before / After",
      "demo.beforeLabel": "BEFORE · RAW DOCKER LOGS",
      "demo.afterLabel": "AFTER · VIGIL ROOT CAUSE & [y] PROMPT",
      "demo.mobBefore": "Raw Logs",
      "demo.mobAfter": "vigil Diagnosis",
      "demo.afterDiag": "● DIAGNOSED · 3 READ-ONLY TOOLS · 685 TOKENS",
      "demo.afterHint": "→ Press [y] to paste the full Markdown prompt into Cursor / Claude Code / Codex",
      "player.title": "WALKTHROUGH · REAL VIGIL TUI VIDEO",
      "jump.launch": "0:00 Launch",
      "jump.picker": "0:04 Picker",
      "jump.watch": "0:08 Watch",
      "jump.crash": "0:12 Crash",
      "jump.fix": "0:17 Root Cause",
      "jump.prompt": "0:21 [p] & [y]",
      "arch.eyebrow": "blueprint",
      "arch.title": "Engineered for <em>daily production work.</em>",
      "bp1.idx": "01 · NOISE CONTROL",
      "bp1.title": "Storm Protection",
      "bp1.body": "Dedup, 60s cooldown, circuit breaker, .vigilignore.",
      "bp2.idx": "02 · PRIVACY",
      "bp2.title": "Security by Default",
      "bp2.body": "Scrubs secrets, blocks .env & symlinks; --read-only mode.",
      "bp2.showRaw": "show raw sample",
      "bp2.applyScrub": "apply redact.Scrub()",
      "bp3.idx": "03 · TELEMETRY",
      "bp3.title": "CPU / RAM & OOM Guard",
      "bp3.body": "Live stats with 90% / 95% OOM early alerts.",
      "bp3.memLabel": "api memory",
      "bp4.idx": "04 · PROVIDERS",
      "bp4.title": "Bring Any LLM",
      "bp4.body": "Gemini AI Studio, offline Ollama, OpenAI, OpenRouter.",
      "bp5.idx": "05 · MEMORY",
      "bp5.title": "Session History",
      "bp5.body": "Redacted Markdown reports saved in .vigil/history/.",
      "bp6.idx": "06 · NATIVE",
      "bp6.title": "Cross-Platform Go",
      "bp6.body": "Single Go binary with Toast alerts and WSL2 paths.",
      "keys.eyebrow": "quickstart & controls",
      "keys.title": "Three commands in. <em>Everything on one key.</em>",
      "qs1.num": "STEP 01",
      "qs2.num": "STEP 02",
      "qs3.num": "STEP 03",
      "qs1.title": "Install Binary",
      "qs1.note": "No Go installed? Grab the prebuilt archive on <a href=\"https://github.com/DuranGZR/Vigil/releases/latest\" target=\"_blank\" rel=\"noopener\">GitHub Releases</a>.",
      "qs2.title": "Set Key Once Globally",
      "qs2.note": "Run <code>vigil init</code> for guided setup · free key at <a href=\"https://aistudio.google.com/apikey\" target=\"_blank\" rel=\"noopener\">aistudio.google.com/apikey</a> or Ollama.",
      "qs3.title": "Attach & Watch",
      "qs3.note": "Uses current folder for code & git_diff · or pass --src <path> from anywhere.",
      "foot.top": "Back to top ↑"
    },
    tr: {
      "page.title": "vigil — Canlı Docker Log Bekçisi & Salt-Okunur AI Dedektif",
      "nav.story": "hikâye",
      "nav.demo": "demo",
      "nav.arch": "mimari",
      "nav.archShort": "mimari",
      "nav.keys": "tuşlar",
      "hero.title1": "Docker loglarında kaybolma.",
      "hero.title2": "Kök nedeni gör.",
      "hero.sub": "Sıfır token Docker bekçisi. Kök nedenli Fix Prompt için [y] tuşuna bas.",
      "hero.copy": "kopyala",
      "hero.ctaPrimary": "Hikâyeyi Kaydır",
      "hero.ctaSecondary": "30sn Demoyu İzle",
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
      "tui.readOnly": "salt-okunur AI araçları · gizli anahtar maskeleme aktif",
      "story.eyebrow": "adım adım akış",
      "story.title": "Çökmeden <em>çözüm prompt'una</em> dört sessiz adım.",
      "ch1.idx": "01 / 04 — İZLE",
      "ch1.title": "Sessizlik <em>sıfır token</em> harcar.",
      "ch1.body": "Gerçek bir hata düşene kadar tek bir LLM çağrısı yapılmaz.",
      "ch2.idx": "02 / 04 — TESPİT & TEKİLLEŞTİR",
      "ch2.title": "Gürültü tek bir <em>sinyale</em> iner.",
      "ch2.body": "Tekrarlayan çökmeler ×N olur; fırtına koruması kotanı korur.",
      "ch3.idx": "03 / 04 — İNCELE",
      "ch3.title": "Koda dokunamayan <em>salt-okunur dedektif.</em>",
      "ch3.body": "5 salt-okunur araçla kod, git diff, kardeş loglar ve container durumu incelenir.",
      "ch4.idx": "04 / 04 — DIŞA AKTAR",
      "ch4.title": "Tek tuşla doğrudan <em>kodlama ajanına.</em>",
      "ch4.body": "[y] ile maskelenmiş Markdown Fix Prompt'u panoya kopyalar.",
      "sc0.k1": "LLM Token",
      "sc0.k2": "Halka Tampon",
      "sc0.k3": "Salt-Okunur AI",
      "sc3.k1": "Tam Paket",
      "sc3.k2": "4 Satır Özet",
      "sc3.k3": "Otomatik Geçmiş",
      "demo.eyebrow": "canlı aksiyon",
      "demo.title": "Ayracı sürükle. <em>Döngüyü izle.</em>",
      "demo.tabFlow": "Canlı Video",
      "demo.tabCompare": "Önce / Sonra",
      "demo.beforeLabel": "ÖNCE · HAM DOCKER LOGLARI",
      "demo.afterLabel": "SONRA · VIGIL KÖK NEDEN & [y] PROMPT",
      "demo.mobBefore": "Ham Loglar",
      "demo.mobAfter": "vigil Teşhisi",
      "demo.afterDiag": "● TEŞHİS EDİLDİ · 3 SALT-OKUNUR ARAÇ · 685 TOKEN",
      "demo.afterHint": "→ [y] ile tam Markdown prompt'u Cursor / Claude Code / Codex'e yapıştır",
      "player.title": "DEMO · GERÇEK VIGIL TUI VİDEOSU",
      "jump.launch": "0:00 Başlat",
      "jump.picker": "0:04 Seçim",
      "jump.watch": "0:08 İzleme",
      "jump.crash": "0:12 Çökme",
      "jump.fix": "0:17 Kök Neden",
      "jump.prompt": "0:21 [p] & [y]",
      "arch.eyebrow": "mimari plan",
      "arch.title": "Günlük <em>üretim ortamı</em> için tasarlandı.",
      "bp1.idx": "01 · GÜRÜLTÜ KONTROLÜ",
      "bp1.title": "Fırtına Koruması",
      "bp1.body": "Tekilleştirme, 60sn cooldown, limit, .vigilignore.",
      "bp2.idx": "02 · GİZLİLİK",
      "bp2.title": "Varsayılan Güvenlik",
      "bp2.body": "Anahtarları maskeler, .env engeller; --read-only modu.",
      "bp2.showRaw": "ham örneği göster",
      "bp2.applyScrub": "redact.Scrub() uygula",
      "bp3.idx": "03 · TELEMETRİ",
      "bp3.title": "CPU / RAM & OOM Koruması",
      "bp3.body": "Canlı metrikler ve %90 / %95 OOM erken uyarısı.",
      "bp3.memLabel": "api belleği",
      "bp4.idx": "04 · SAĞLAYICILAR",
      "bp4.title": "İstediğin LLM'i Bağla",
      "bp4.body": "Gemini AI Studio, yerel Ollama, OpenAI, OpenRouter.",
      "bp5.idx": "05 · HAFIZA",
      "bp5.title": "Oturum Geçmişi",
      "bp5.body": "Maskelenmiş Markdown raporlar .vigil/history/ altında.",
      "bp6.idx": "06 · YEREL İKİLİ",
      "bp6.title": "Çapraz Platform Go",
      "bp6.body": "Toast bildirimli ve WSL2 uyumlu tek Go ikili dosyası.",
      "keys.eyebrow": "hızlı kurulum & kontrol",
      "keys.title": "Üç komutla kur. <em>Her şey tek tuşta.</em>",
      "qs1.num": "ADIM 01",
      "qs2.num": "ADIM 02",
      "qs3.num": "ADIM 03",
      "qs1.title": "İkili Dosyayı Kur",
      "qs1.note": "Go kurulu değil mi? <a href=\"https://github.com/DuranGZR/Vigil/releases/latest\" target=\"_blank\" rel=\"noopener\">GitHub Releases</a>'tan hazır arşivi indir.",
      "qs2.title": "Anahtarı Global Kaydet",
      "qs2.note": "Rehberli kurulum için <code>vigil init</code> çalıştır · ücretsiz anahtar: <a href=\"https://aistudio.google.com/apikey\" target=\"_blank\" rel=\"noopener\">aistudio.google.com/apikey</a> veya Ollama.",
      "qs3.title": "Bağlan & İzle",
      "qs3.note": "Kod ve git_diff için mevcut klasörü kullanır · başka yerden --src <yol> ver.",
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
    { k: "y", lbl: "copy full", lblTr: "kopyala", en: ["Copy Full AI Fix Prompt", "Copies a redacted Markdown bundle with root cause, highlighted code snippet, git diff hint, context logs, and verification command.", "Cursor · Claude Code · Antigravity · Codex · OpenCode"], tr: ["Tam AI Fix Prompt Kopyala", "Kök neden, vurgulanan kod parçası, git diff ipucu, bağlam logları ve doğrulama komutunu içeren maskelenmiş Markdown paketini kopyalar.", "Cursor · Claude Code · Antigravity · Codex · OpenCode"] },
    { k: "Y", lbl: "compact", lblTr: "kısa", en: ["Copy Compact Prompt", "Copies a crisp 4-line summary prompt when you already have the file open in your editor.", "Shift+y → 4-line minimal prompt"], tr: ["Kısa Prompt Kopyala", "Dosya zaten editörde açıksa 4 satırlık özet çözüm prompt'unu panoya alır.", "Shift+y → 4 satırlık özet prompt"] },
    { k: "p", lbl: "preview", lblTr: "önizle", en: ["Toggle Prompt Preview", "Opens the full scrollable AI Fix Prompt inside the right panel with clean word-boundary wrapping.", "↑/↓ scroll · Esc close"], tr: ["Prompt Önizlemeyi Aç", "Tam AI Fix Prompt'u sağ panelde kelime sınırlarından temiz kırılmış şekilde kaydırılabilir açar.", "↑/↓ kaydır · Esc kapat"] },
    { k: "?", lbl: "follow-up", lblTr: "ek soru", en: ["Ask Follow-Up Question", "Opens an inline prompt to ask deeper questions about the selected incident using the same context.", "Example: Could this affect guest checkout?"], tr: ["Ek Soru Sor", "Seçili hata hakkında aynı bağlamı kullanarak anında ek soru sormanı sağlar.", "Örnek: Bu misafir sepetini de etkiler mi?"] },
    { k: "/", lbl: "filter", lblTr: "filtre", en: ["Live Incident Filter", "Filters incidents by service, error headline, or source file path in real time.", "Esc clears active filter"], tr: ["Canlı Hata Filtresi", "Hataları servis adı, mesaj veya dosya yoluna göre anlık olarak filtreler.", "Esc aktif filtreyi temizler"] },
    { k: "i", lbl: "ignore", lblTr: "yoksay", en: ["Ignore / Manage Muted", "Writes the selected error fingerprint to .vigilignore so noisy dev warnings stay silent. Press [u] anytime to view and unmute rules right inside the TUI.", "Supports sig:, re:, and substring · [u] manages rules"], tr: ["Yoksay / Susturmayı Yönet", "Seçili hata parmak izini .vigilignore dosyasına ekler. [u] tuşuyla susturulmuş kuralları doğrudan arayüzden görüp geri açabilirsin.", "sig:, re: ve düz metin · [u] ile yönet"] },
    { k: "d", lbl: "resolve", lblTr: "çözüldü", en: ["Resolve / Clear Incidents", "Removes the selected incident and resets its cooldown without adding it to .vigilignore — if the bug recurs, vigil alerts fresh. Shift+D clears all.", "d resolve selected · D clear all · does not mute"], tr: ["Çözüldü / Temizle", "Seçili hatayı .vigilignore'a eklemeden listeden kaldırır ve cooldown'u sıfırlar; tekrar çıkarsa anında yakalar. Shift+D tümünü temizler.", "d seçiliyi kaldır · D tümünü temizle"] },
    { k: "s", lbl: "service", lblTr: "servis", en: ["Cycle Service Filter", "Steps through all → each Compose service (e.g. backend, frontend, postgres) to isolate both incidents and live stream logs on one keypress.", "s cycle · Esc resets to all services"], tr: ["Servis Filtresi", "Tek tuşla tüm servisler → backend → frontend → postgres arasında geçiş yaparak hataları ve log akışını yalıtır.", "s geçiş yap · Esc tümüne dön"] },
    { k: "o", lbl: "open", lblTr: "editör", en: ["Open in Editor", "Jumps straight to the diagnosed file:line in Cursor or VS Code (or VIGIL_EDITOR). Translates container bind-mount paths automatically.", "o open file:line · VIGIL_EDITOR supported"], tr: ["Editörde Aç", "Teşhis edilen dosya:satır konumunu doğrudan Cursor veya VS Code (ya da VIGIL_EDITOR) içinde açar.", "o dosya:satır aç · VIGIL_EDITOR destekli"] },
    { k: "z", lbl: "zoom", lblTr: "büyüt", en: ["Zoom Single Pane", "Expands the focused pane full-screen (or double-click its title). Drag panel borders to resize, press ←/→ or Shift+Wheel to pan, and = to reset.", "z / DblClick zoom · Drag resize · H help"], tr: ["Tek Panel Büyüt", "Odaklı paneli tam ekran yapar (veya başlığına çift tıkla). Kenarları sürükleyip boyutlandır, ←/→ ile yana kaydır, = ile sıfırla.", "z / Çift tık büyüt · Sürükle boyutlandır · H yardım"] },
    { k: "H", lbl: "help", lblTr: "yardım", en: ["Shortcuts & Mouse Guide", "Opens a clean in-terminal cheat sheet covering all prompt, triage, service, editor, mouse wheel, pan, zoom, and splitter controls.", "H / F1 open · Esc close · l copies stream logs"], tr: ["Kısayol & Mouse Rehberi", "Tüm prompt, temizleme, servis, editör, mouse kaydırma, yatay kaydırma, zoom ve sürükleme kısayollarını terminal içinde açar.", "H / F1 aç · Esc kapat · l logları kopyala"] },
  ];

  const INSTALL_CMDS = {
    go: "go install github.com/DuranGZR/Vigil/cmd/vigil@latest",
    win: "git clone https://github.com/DuranGZR/Vigil && cd Vigil && go build -o bin\\vigil.exe ./cmd/vigil",
    src: "git clone https://github.com/DuranGZR/Vigil && cd Vigil && make build"
  };

  const PROVIDER_SNIPPETS = {
    gemini: "VIGIL_MODEL=gemini-flash-lite-latest\nGEMINI_API_KEY=AIza...",
    ollama: "VIGIL_BASE_URL=http://localhost:11434/v1\nVIGIL_MODEL=qwen2.5-coder:3b\n# keyless local mode",
    openai: "VIGIL_BASE_URL=https://api.openai.com/v1\nVIGIL_MODEL=gpt-4o-mini\nVIGIL_API_KEY=sk-...",
    openrouter: "VIGIL_BASE_URL=https://openrouter.ai/api/v1\nVIGIL_MODEL=anthropic/claude-3.5-sonnet\nVIGIL_API_KEY=sk-or-..."
  };

  const WALKTHROUGH_PHASES = [
    { at: 0, phase: { en: "00:00 · LAUNCH", tr: "00:00 · BAŞLAT" }, en: "Start vigil in a side terminal with --src . to unlock host code context and git_diff.", tr: "Yan terminalde vigil --src . çalıştırarak kod bağlamı ve git_diff desteğini aç." },
    { at: 3.87, phase: { en: "00:04 · PICKER", tr: "00:04 · SEÇİM" }, en: "Browse running Docker Compose groups and standalone containers with ↑/↓ and press Enter to attach.", tr: "Çalışan Docker Compose projeleri ve container'lar arasında ↑/↓ ile gezin, Enter ile bağlan." },
    { at: 8.27, phase: { en: "00:08 · WATCHING", tr: "00:08 · İZLEME" }, en: "Healthy INFO and WARN logs stream live at zero LLM tokens until a real crash hits.", tr: "Sağlıklı INFO ve WARN logları gerçek bir hata düşene kadar sıfır token ile canlı akar." },
    { at: 12.17, phase: { en: "00:12 · CRASH & DEDUP", tr: "00:12 · ÇÖKME & DEDUP" }, en: "Repeated TypeError lines collapse into ×4 [SPIKE] while read-only tools investigate the source.", tr: "Tekrarlayan TypeError satırları ×4 [SPIKE] olarak katlanır; salt-okunur araçlar kodu inceler." },
    { at: 16.57, phase: { en: "00:17 · ROOT CAUSE", tr: "00:17 · KÖK NEDEN" }, en: "Line 42 in src/orders.ts is isolated with the exact root cause, evidence, and suggested fix (685 tok).", tr: "src/orders.ts:42 satırı kök neden, kanıt ve önerilen çözümle birlikte çıkarılır (685 tok)." },
    { at: 20.87, phase: { en: "00:21 · [p] PREVIEW & [y] COPY", tr: "00:21 · [p] ÖNİZLE & [y] KOPYALA" }, en: "Scroll the full Markdown AI Fix Prompt with [p]/[j] and copy it cleanly to your clipboard with [y].", tr: "[p]/[j] ile tam Markdown Fix Prompt'u incele ve [y] ile tek tuşla panoya kopyala." }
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
    document.title = dict["page.title"];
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
      const active = b.dataset.lang === lang;
      b.classList.toggle("active", active);
      b.setAttribute("aria-pressed", String(active));
    });
    stageLabel.textContent = stageLabels[lang][currentStep];
    renderCockpit();
    renderKeyBoard();
    renderKeyDetail(activeKey);
    updateWalkthroughCaption(playerTime);
    updateRedactToggleText();
    renderOomState();
  }

  document.querySelectorAll(".lang-switch button").forEach((b) => {
    b.addEventListener("click", () => applyLang(b.dataset.lang));
  });
  document.getElementById("footerLangToggle").addEventListener("click", () => {
    applyLang(lang === "en" ? "tr" : "en");
  });

  // ---------- Smooth Inertia Scroll & Continuous Scroll Choreography ----------
  const scrollBar = document.getElementById("scrollBar");
  const navLinks = Array.from(document.querySelectorAll(".nav-links a, .mobile-nav a"));
  const heroTopEl = document.querySelector(".hero-top");
  const heroCockpitEl = document.getElementById("heroCockpit");
  const rulerLeft = document.querySelector(".ruler-left");
  const rulerRight = document.querySelector(".ruler-right");
  const storyChaptersEl = document.getElementById("storyChapters");
  const storyStageWrapEl = document.querySelector(".story-stage-wrap");
  let storySyncFn = null;
  const prefersReduced = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  function maxScrollY() {
    const doc = document.documentElement;
    return Math.max(0, doc.scrollHeight - doc.clientHeight);
  }

  let choreographyTicking = false;
  let storyManualLock = false;
  function updateScrollChoreography(y) {
    const max = maxScrollY();
    const pct = max > 0 ? Math.min(100, Math.max(0, (y / max) * 100)) : 0;
    scrollBar.style.width = `${pct}%`;

    // Active nav tracking
    let activeSec = "";
    ["story", "demo", "architecture", "keys"].forEach((id) => {
      const el = document.getElementById(id);
      if (!el) return;
      const r = el.getBoundingClientRect();
      if (r.top <= 220) activeSec = id;
    });
    navLinks.forEach((a) => a.classList.toggle("active", a.dataset.section === activeSec));

    const isMobileOrCoarse = window.innerWidth <= 768 || !window.matchMedia("(pointer: fine)").matches;
    if (!prefersReduced() && !isMobileOrCoarse && window.innerHeight < 1400) {
      // Gentle margin ruler parallax
      const ry = `${(-y * 0.22).toFixed(1)}px`;
      if (rulerLeft) rulerLeft.style.backgroundPositionY = ry;
      if (rulerRight) rulerRight.style.backgroundPositionY = ry;

      // Subtle Hero lift & Cockpit settle-into-flat choreography
      const p = Math.min(1, Math.max(0, y / 460));
      if (heroTopEl) {
        heroTopEl.style.setProperty("--hero-y", `${(-p * 26).toFixed(1)}px`);
        heroTopEl.style.setProperty("--hero-op", `${(1 - p * 0.42).toFixed(3)}`);
      }
      if (heroCockpitEl) {
        const settle = Math.min(1, Math.max(0, y / 280));
        heroCockpitEl.style.setProperty("--cockpit-scale", `${(0.988 + settle * 0.012).toFixed(4)}`);
        heroCockpitEl.style.setProperty("--cockpit-rx", `${((1 - settle) * 1.8).toFixed(2)}deg`);
        heroCockpitEl.style.setProperty("--cockpit-y", `${((1 - settle) * 6).toFixed(1)}px`);
      }
    } else {
      if (heroTopEl) {
        heroTopEl.style.setProperty("--hero-y", "0px");
        heroTopEl.style.setProperty("--hero-op", "1");
      }
      if (heroCockpitEl) {
        heroCockpitEl.style.setProperty("--cockpit-scale", "1");
        heroCockpitEl.style.setProperty("--cockpit-rx", "0deg");
        heroCockpitEl.style.setProperty("--cockpit-y", "0px");
      }
    }

    // Continuous Story Rail progress & sticky-card alignment sync
    if (storySyncFn) {
      storySyncFn();
    } else if (storyChaptersEl && !storyManualLock) {
      const sr = storyChaptersEl.getBoundingClientRect();
      const railEl = document.getElementById("storyRailFill");
      if (railEl && sr.height > 0) {
        const anchor = window.innerHeight * 0.42;
        const progress = Math.min(1, Math.max(0, (anchor - sr.top) / sr.height));
        const fillPct = Math.max(8, progress * 100);
        railEl.style.height = `${fillPct.toFixed(1)}%`;
      }
    }
  }

  function onScroll() {
    if (choreographyTicking) return;
    choreographyTicking = true;
    requestAnimationFrame(() => {
      updateScrollChoreography(window.scrollY);
      choreographyTicking = false;
    });
  }
  window.addEventListener("scroll", onScroll, { passive: true });

  // Desktop Lenis-style exponential-damping inertia wheel scroller
  let smoothEnabled = false;
  let smoothTarget = window.scrollY;
  let smoothCurrent = window.scrollY;
  let smoothRaf = null;
  let smoothLastTs = 0;

  function canAncestorScroll(node, deltaY) {
    let el = node && node.nodeType === 1 ? node : null;
    while (el && el !== document.body && el !== document.documentElement) {
      const style = window.getComputedStyle(el);
      const overflowY = style.overflowY;
      if ((overflowY === "auto" || overflowY === "scroll") && el.scrollHeight > el.clientHeight + 2) {
        const atTop = el.scrollTop <= 0;
        const atBottom = el.scrollTop + el.clientHeight >= el.scrollHeight - 1;
        if ((deltaY < 0 && !atTop) || (deltaY > 0 && !atBottom)) return true;
      }
      el = el.parentElement;
    }
    return false;
  }

  function smoothStep(ts) {
    if (!smoothLastTs) smoothLastTs = ts;
    const dt = Math.min(0.05, Math.max(0.001, (ts - smoothLastTs) / 1000));
    smoothLastTs = ts;

    const alpha = 1 - Math.exp(-dt * 10);
    smoothCurrent += (smoothTarget - smoothCurrent) * alpha;
    if (Math.abs(smoothTarget - smoothCurrent) < 0.35) {
      smoothCurrent = smoothTarget;
      window.scrollTo(0, smoothCurrent);
      updateScrollChoreography(smoothCurrent);
      smoothRaf = null;
      smoothLastTs = 0;
      return;
    }
    window.scrollTo(0, smoothCurrent);
    updateScrollChoreography(smoothCurrent);
    smoothRaf = requestAnimationFrame(smoothStep);
  }

  function glideTo(destY) {
    const clamped = Math.max(0, Math.min(maxScrollY(), destY));
    if (!smoothEnabled) {
      window.scrollTo({ top: clamped, behavior: prefersReduced() ? "auto" : "smooth" });
      return;
    }
    smoothTarget = clamped;
    if (!smoothRaf) {
      smoothLastTs = 0;
      smoothRaf = requestAnimationFrame(smoothStep);
    }
  }

  function stopSmooth() {
    if (smoothRaf) {
      cancelAnimationFrame(smoothRaf);
      smoothRaf = null;
    }
    smoothLastTs = 0;
    smoothCurrent = window.scrollY;
    smoothTarget = window.scrollY;
  }

  function initSmoothScroll() {
    const isFinePointer = window.matchMedia("(pointer: fine)").matches;
    if (!isFinePointer || prefersReduced() || maxScrollY() <= 40) return;

    smoothEnabled = true;
    smoothTarget = window.scrollY;
    smoothCurrent = window.scrollY;
    document.documentElement.classList.add("smooth-active");

    window.addEventListener("wheel", (e) => {
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      if (Math.abs(e.deltaX) > Math.abs(e.deltaY)) return;
      if (canAncestorScroll(e.target, e.deltaY)) return;
      e.preventDefault();
      if (!smoothRaf) {
        smoothCurrent = window.scrollY;
        smoothTarget = window.scrollY;
      }
      const delta = e.deltaMode === 1 ? e.deltaY * 32 : e.deltaMode === 2 ? e.deltaY * window.innerHeight : e.deltaY;
      smoothTarget = Math.max(0, Math.min(maxScrollY(), smoothTarget + delta));
      if (!smoothRaf) {
        smoothLastTs = 0;
        smoothRaf = requestAnimationFrame(smoothStep);
      }
    }, { passive: false });

    // Never fight scrollbar drags, touch gestures, or native keyboard scrolling
    window.addEventListener("mousedown", (e) => {
      if (e.clientX >= document.documentElement.clientWidth - 2) stopSmooth();
    }, { passive: true });
    window.addEventListener("touchstart", stopSmooth, { passive: true });
    window.addEventListener("keydown", (e) => {
      const k = e.key;
      if (k === "PageDown" || k === "PageUp" || k === "Home" || k === "End" || k === " " || k === "ArrowDown" || k === "ArrowUp") {
        stopSmooth();
      }
    }, { passive: true });
    window.addEventListener("resize", () => {
      smoothTarget = Math.max(0, Math.min(maxScrollY(), smoothTarget));
    }, { passive: true });

    // Sync inertia state when user drags scrollbar or jumps via browser UI
    window.addEventListener("scroll", () => {
      if (!smoothRaf) {
        smoothCurrent = window.scrollY;
        smoothTarget = window.scrollY;
      }
    }, { passive: true });
  }

  // Smooth anchor gliding for in-page navigation links
  document.querySelectorAll('a[href^="#"]').forEach((link) => {
    link.addEventListener("click", (e) => {
      const id = link.getAttribute("href").slice(1);
      if (!id) return;
      if (id === "top") {
        e.preventDefault();
        glideTo(0);
        return;
      }
      const target = document.getElementById(id);
      if (!target) return;
      e.preventDefault();
      const top = target.getBoundingClientRect().top + window.scrollY - 56;
      glideTo(top);
    });
  });

  initSmoothScroll();
  updateScrollChoreography(window.scrollY);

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
      document.querySelectorAll(".install-tabs button").forEach((x) => {
        x.classList.remove("active");
        x.setAttribute("aria-selected", "false");
      });
      b.classList.add("active");
      b.setAttribute("aria-selected", "true");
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
    `).join("") || `<div style="padding:18px 13px;color:#6b6b76;font-size:11px;">${
      lang === "tr"
        ? `"${escapeHTML(filterQuery)}" ile eşleşen hata yok`
        : `No incidents match "${escapeHTML(filterQuery)}"`
    }</div>`;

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
        <div class="qa"><strong>${lang === "tr" ? "sen" : "you"}</strong>${lang === "tr" ? "Bu misafir sepetini de etkiler mi?" : "Could this hit guest checkout?"}</div>
        <div class="qa"><strong>vigil</strong>${lang === "tr" ? "Evet — orders.ts:42 satırındaki optional chaining hem misafir hem promosyonsuz sepetleri korur." : "Yes — optional chaining at orders.ts:42 fixes both guest and promo-less carts."}</div>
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

  function setStep(idx, fromClick) {
    currentStep = Math.max(0, Math.min(3, idx));
    chapters.forEach((c, i) => c.classList.toggle("active", i === currentStep));
    scenes.forEach((s, i) => s.classList.toggle("active", i === currentStep));
    stagePills.forEach((p) => {
      const active = Number(p.dataset.stageBtn) === currentStep;
      p.classList.toggle("active", active);
      p.setAttribute("aria-selected", String(active));
    });
    if (fromClick) {
      storyManualLock = true;
      storyRailFill.style.height = `${(currentStep + 1) * 25}%`;
      setTimeout(() => { storyManualLock = false; }, 450);
    }
    stageLabel.textContent = stageLabels[lang][currentStep];
  }

  chapters.forEach((ch) => {
    ch.addEventListener("click", () => setStep(Number(ch.dataset.step), true));
  });
  stagePills.forEach((p) => {
    p.addEventListener("click", () => setStep(Number(p.dataset.stageBtn), true));
  });

  storySyncFn = () => {
    if (!storyChaptersEl || storyManualLock) return;
    const sr = storyChaptersEl.getBoundingClientRect();
    let alignY = window.innerHeight * 0.36;
    if (storyStageWrapEl && window.innerWidth > 1024) {
      const stageR = storyStageWrapEl.getBoundingClientRect();
      if (stageR.height > 0) alignY = stageR.top + stageR.height * 0.42;
    }

    if (storyRailFill && sr.height > 0) {
      const progress = Math.min(1, Math.max(0, (alignY - sr.top) / sr.height));
      const fillPct = Math.max(8, progress * 100);
      storyRailFill.style.height = `${fillPct.toFixed(1)}%`;
    }

    // Only auto-switch chapters via scroll on desktop (> 1024px) where chapters are stacked beside the sticky card
    if (window.innerWidth <= 1024) return;
    if (sr.top >= window.innerHeight || sr.bottom <= 0) return;

    let bestIdx = currentStep;
    let bestDist = Infinity;
    chapters.forEach((ch, i) => {
      const heading = ch.querySelector("h3") || ch;
      const hr = heading.getBoundingClientRect();
      const headingCenter = hr.top + hr.height * 0.5;
      const dist = Math.abs(headingCenter - alignY);
      if (dist < bestDist) {
        bestDist = dist;
        bestIdx = i;
      }
    });
    if (bestIdx !== currentStep) {
      setStep(bestIdx, false);
    }
  };
  storySyncFn();

  // ---------- 02 Tabbed Demo Stage ----------
  const demoPanelFlow = document.getElementById("demoPanelFlow");
  const demoPanelCompare = document.getElementById("demoPanelCompare");
  document.querySelectorAll("[data-demo-tab]").forEach((tab) => {
    tab.addEventListener("click", () => {
      const target = tab.dataset.demoTab;
      document.querySelectorAll("[data-demo-tab]").forEach((t) => {
        const active = t === tab;
        t.classList.toggle("active", active);
        t.setAttribute("aria-selected", String(active));
      });
      demoPanelFlow.classList.toggle("active", target === "flow");
      demoPanelCompare.classList.toggle("active", target === "compare");
      if (target === "compare") {
        stopWalkthrough();
      } else if (!userPaused && !window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
        startWalkthrough();
      }
    });
  });

  // ---------- 02 Before / After slider ----------
  const baRange = document.getElementById("baRange");
  const baAfter = document.getElementById("baAfter");
  const baDivider = document.getElementById("baDivider");
  const baHandle = document.getElementById("baHandle");
  function updateBA(val) {
    baAfter.style.clipPath = `inset(0 0 0 ${val}%)`;
    baDivider.style.left = `clamp(0.5px, ${val}%, calc(100% - 0.5px))`;
    baHandle.style.left = `clamp(18px, ${val}%, calc(100% - 18px))`;
  }
  baRange.addEventListener("input", () => updateBA(baRange.value));
  updateBA(50);

  // Mobile tap-to-compare toggle (no drag hijacking on touch screens)
  const baWrap = document.getElementById("baWrap");
  document.querySelectorAll("[data-ba-view]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const view = btn.dataset.baView;
      document.querySelectorAll("[data-ba-view]").forEach((b) => {
        const active = b === btn;
        b.classList.toggle("active", active);
        b.setAttribute("aria-selected", String(active));
      });
      baWrap.classList.toggle("show-before", view === "before");
      baWrap.classList.toggle("show-after", view === "after");
    });
  });

  // ---------- 02 Real HD Video Walkthrough Player ----------
  const demoVideo = document.getElementById("demoVideo");
  const videoWrap = document.getElementById("videoWrap");
  const videoOverlayPlay = document.getElementById("videoOverlayPlay");
  const playerPhase = document.getElementById("playerPhase");
  const playerCaption = document.getElementById("playerCaption");
  const playerToggle = document.getElementById("playerToggle");
  const playerFullscreen = document.getElementById("playerFullscreen");
  const playerScrub = document.getElementById("playerScrub");
  const playerFill = document.getElementById("playerFill");
  const playerClock = document.getElementById("playerClock");
  const jumpBtns = Array.from(document.querySelectorAll(".chapter-jumps button"));
  let playerTime = 0;
  let userPaused = false;

  function fmtSec(sec) {
    const s = Math.max(0, Math.floor(sec));
    const m = Math.floor(s / 60);
    const r = String(s % 60).padStart(2, "0");
    return `${String(m).padStart(2, "0")}:${r}`;
  }

  function videoDuration() {
    return demoVideo && Number.isFinite(demoVideo.duration) && demoVideo.duration > 0 ? demoVideo.duration : 31.83;
  }

  function updateWalkthroughCaption(t) {
    let active = WALKTHROUGH_PHASES[0];
    for (const p of WALKTHROUGH_PHASES) {
      if (t >= p.at - 0.05) active = p;
    }
    playerPhase.textContent = active.phase[lang];
    playerCaption.textContent = active[lang];
    jumpBtns.forEach((b) => b.classList.toggle("active", Math.abs(Number(b.dataset.jump) - active.at) < 0.1));
  }

  function syncPlayerUI() {
    if (!demoVideo) return;
    const dur = videoDuration();
    playerTime = demoVideo.currentTime || 0;
    playerScrub.max = String(dur.toFixed(2));
    playerScrub.value = String(playerTime);
    playerFill.style.width = `${Math.min(100, (playerTime / dur) * 100)}%`;
    playerClock.textContent = `${fmtSec(playerTime)} / ${fmtSec(dur)}`;
    const isPlaying = !demoVideo.paused && !demoVideo.ended;
    playerToggle.textContent = isPlaying ? "❚❚" : "▶";
    videoWrap.classList.toggle("is-playing", isPlaying);
    updateWalkthroughCaption(playerTime);
  }

  function startWalkthrough() {
    if (!demoVideo) return;
    demoVideo.play().then(syncPlayerUI).catch(syncPlayerUI);
  }

  function stopWalkthrough() {
    if (!demoVideo) return;
    demoVideo.pause();
    syncPlayerUI();
  }

  function toggleWalkthrough() {
    if (!demoVideo) return;
    if (!demoVideo.paused && !demoVideo.ended) {
      userPaused = true;
      stopWalkthrough();
    } else {
      userPaused = false;
      startWalkthrough();
    }
  }

  if (demoVideo) {
    demoVideo.addEventListener("loadedmetadata", syncPlayerUI);
    demoVideo.addEventListener("timeupdate", syncPlayerUI);
    demoVideo.addEventListener("play", syncPlayerUI);
    demoVideo.addEventListener("pause", syncPlayerUI);
    demoVideo.addEventListener("click", toggleWalkthrough);
  }
  if (videoOverlayPlay) {
    videoOverlayPlay.addEventListener("click", (e) => {
      e.stopPropagation();
      toggleWalkthrough();
    });
  }
  playerToggle.addEventListener("click", toggleWalkthrough);

  if (playerFullscreen && videoWrap) {
    playerFullscreen.addEventListener("click", () => {
      if (document.fullscreenElement) {
        document.exitFullscreen().catch(() => {});
      } else if (demoVideo && demoVideo.requestFullscreen) {
        demoVideo.requestFullscreen().catch(() => {});
      } else if (videoWrap.requestFullscreen) {
        videoWrap.requestFullscreen().catch(() => {});
      }
    });
  }

  playerScrub.addEventListener("input", () => {
    if (!demoVideo) return;
    demoVideo.currentTime = Number(playerScrub.value);
    syncPlayerUI();
  });
  jumpBtns.forEach((b) => {
    b.addEventListener("click", () => {
      if (!demoVideo) return;
      userPaused = false;
      demoVideo.currentTime = Number(b.dataset.jump);
      startWalkthrough();
    });
  });
  syncPlayerUI();

  // Auto-play muted video when scrolled into view unless reduced motion or manually paused.
  const playerFrame = document.querySelector(".player-frame");
  if (playerFrame && demoVideo) {
    const playerObs = new IntersectionObserver((entries) => {
      entries.forEach((e) => {
        if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
        if (e.isIntersecting && !userPaused && demoPanelFlow.classList.contains("active")) {
          startWalkthrough();
        } else if (!e.isIntersecting && !demoVideo.paused) {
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
    { pct: 62, high: false, txt: { en: "healthy · cpu 18.3% · pids 14", tr: "sağlıklı · cpu %18.3 · pids 14" } },
    { pct: 78, high: false, txt: { en: "rising · cpu 34.1% · pids 19", tr: "yükseliyor · cpu %34.1 · pids 19" } },
    { pct: 93, high: true, txt: { en: "WARN OOM risk ≥ 90% · alert sent", tr: "UYARI OOM riski ≥ %90 · bildirim atıldı" } }
  ];
  let oomIdx = 0;
  function renderOomState() {
    const st = oomStates[oomIdx];
    oomFill.style.width = `${st.pct}%`;
    oomFill.classList.toggle("high", st.high);
    oomPct.textContent = `${st.pct}%`;
    oomStatus.textContent = st.txt[lang];
    oomStatus.style.color = st.high ? "#fb7185" : "#a1a1aa";
  }
  setInterval(() => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    oomIdx = (oomIdx + 1) % oomStates.length;
    renderOomState();
  }, 2800);

  // Provider tabs
  const provSnippet = document.getElementById("provSnippet");
  document.querySelectorAll("#provTabs button").forEach((b) => {
    b.addEventListener("click", () => {
      document.querySelectorAll("#provTabs button").forEach((x) => {
        x.classList.remove("active");
        x.setAttribute("aria-selected", "false");
      });
      b.classList.add("active");
      b.setAttribute("aria-selected", "true");
      provSnippet.textContent = PROVIDER_SNIPPETS[b.dataset.prov];
    });
  });

  // ---------- 04 Interactive Keyboard Map (6 primary + 6 secondary) ----------
  const kbGrid = document.getElementById("kbGrid");
  const kbSecondary = document.getElementById("kbSecondary");
  const kbKey = document.getElementById("kbKey");
  const kbTitle = document.getElementById("kbTitle");
  const kbDesc = document.getElementById("kbDesc");
  const kbEx = document.getElementById("kbEx");
  let activeKey = "y";

  function renderKeyBoard() {
    const primary = KEYS.slice(0, 6);
    const secondary = KEYS.slice(6);
    kbGrid.innerHTML = primary.map((item) => `
      <button type="button" class="keycap ${item.k === activeKey ? "active" : ""}" data-k="${item.k}">
        <span class="k">${item.k}</span>
        <span class="lbl">${lang === "tr" ? item.lblTr : item.lbl}</span>
      </button>
    `).join("");
    kbSecondary.innerHTML = secondary.map((item) => `
      <button type="button" class="${item.k === activeKey ? "active" : ""}" data-k="${item.k}">
        <strong>${item.k}</strong><span>${lang === "tr" ? item.lblTr : item.lbl}</span>
      </button>
    `).join("");
    document.querySelectorAll("#kbGrid .keycap, #kbSecondary button").forEach((btn) => {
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
    document.querySelectorAll("#kbGrid .keycap, #kbSecondary button").forEach((btn) => {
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
