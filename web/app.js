(() => {
  const I18N = {
    en: {
      "page.title": "vigil — Docker log monitoring and AI root cause analysis",
      "nav.story": "story",
      "nav.demo": "demo",
      "nav.arch": "architecture",
      "nav.archShort": "arch",
      "nav.keys": "quickstart",
      "hero.title1": "Stop reading Docker logs.",
      "hero.title2": "See the root cause.",
      "hero.sub": "Vigil groups repeated Docker errors, checks your code and prepares a fix prompt for your coding agent. Watching logs costs zero tokens. AI analysis uses your provider.",
      "hero.copy": "copy",
      "hero.ctaPrimary": "Get started",
      "hero.ctaSecondary": "Watch film · 56s",
      "film.title": "Product film",
      "film.try": "Interactive demo",
      "film.install": "Install vigil",
      "film.sound": "Watch with sound",
      "film.replay": "Replay",
      "film.retry": "Video unavailable · Retry",
      "tui.watching": "watching",
      "tui.incidents": "INCIDENTS",
      "tui.streamTitle": "STREAM",
      "tui.filterPh": "/ filter...",
      "tui.actFull": "full",
      "tui.actCompact": "compact",
      "tui.actPreview": "preview",
      "tui.actAsk": "ask",
      "tui.kScroll": "scroll",
      "tui.kPane": "pane",
      "tui.kZoom": "zoom",
      "tui.kPrompt": "prompt",
      "tui.kRemove": "remove",
      "tui.kSvc": "svc",
      "tui.kLogs": "logs",
      "tui.kHelp": "help",
      "tui.kClose": "close",
      "tui.kBack": "back",
      "tui.kCopyFull": "copy full",
      "tui.kCopyCompact": "copy compact",
      "tui.restore": "restore demo incidents",
      "tui.readOnly": "read-only AI tools · secret redaction active",
      "story.eyebrow": "scroll narrative",
      "story.title": "From a Docker error to a <em>fix prompt.</em>",
      "ch1.idx": "01 / 04 — WATCH",
      "ch1.title": "Watch logs with <em>zero tokens.</em>",
      "ch1.body": "Vigil detects errors locally. Automatic analysis can call your model when an error appears.",
      "ch2.idx": "02 / 04 — DETECT & DEDUP",
      "ch2.title": "Four errors, <em>one incident.</em>",
      "ch2.body": "A repeat counter and cooldown keep the same stack trace from triggering analysis on every retry.",
      "ch3.idx": "03 / 04 — INVESTIGATE",
      "ch3.title": "Inspect the evidence <em>without editing files.</em>",
      "ch3.body": "Five read-only tools inspect source files, Git changes, service logs and container state.",
      "ch4.idx": "04 / 04 — EXPORT",
      "ch4.title": "Take the diagnosis <em>to your editor.</em>",
      "ch4.body": "Preview with [p], copy with [y], then paste into Cursor, Claude Code or Codex. Review the proposed changes before applying them.",
      "sc0.k1": "LLM Tokens",
      "sc0.k2": "Ring Buffer",
      "sc0.k3": "Read-Only AI",
      "sc3.k1": "Full Bundle",
      "sc3.k2": "4-Line Compact",
      "sc3.k3": "Auto History",
      "demo.eyebrow": "in action",
      "demo.title": "See why <em>checkout failed.</em>",
      "demo.tabFlow": "Terminal tour",
      "demo.tabCompare": "Before / After",
      "demo.beforeLabel": "BEFORE · RAW DOCKER LOGS",
      "demo.afterLabel": "AFTER · VIGIL ROOT CAUSE & [y] PROMPT",
      "demo.mobBefore": "Raw Logs",
      "demo.mobAfter": "vigil Diagnosis",
      "demo.afterDiag": "● DIAGNOSED · 3 READ-ONLY TOOLS · 685 TOKENS",
      "demo.afterHint": "→ Press [y] to copy the prompt, then paste it into your editor",
      "player.title": "VIGIL TUI · SAMPLE DATA",
      "jump.launch": "0:00 Launch",
      "jump.picker": "0:03 Picker",
      "jump.watch": "0:07 Watch",
      "jump.crash": "0:11 Crash",
      "jump.fix": "0:15 Root Cause",
      "jump.prompt": "0:21 [p] & [y]",
      "arch.eyebrow": "blueprint",
      "arch.title": "How Vigil handles <em>your data.</em>",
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
      "bp4.title": "Choose your provider",
      "bp4.body": "Gemini AI Studio, offline Ollama, OpenAI, OpenRouter.",
      "bp5.idx": "05 · MEMORY",
      "bp5.title": "Session History",
      "bp5.body": "Redacted Markdown reports saved in .vigil/history/.",
      "bp6.idx": "06 · NATIVE",
      "bp6.title": "Cross-Platform Go",
      "bp6.body": "Single Go binary with Toast alerts and WSL2 paths.",
      "keys.eyebrow": "quickstart & controls",
      "keys.title": "Start watching in <em>three commands.</em>",
      "qs1.num": "STEP 01",
      "qs2.num": "STEP 02",
      "qs3.num": "STEP 03",
      "qs1.title": "Install Vigil",
      "qs1.note": "Requires Go 1.26+ or the <a href=\"https://github.com/DuranGZR/Vigil/releases/tag/v1.3.1\">Windows x64 download</a>.",
      "qs2.title": "Choose a model",
      "qs2.note": "Use your provider key or local Ollama. Skip setup for log monitoring without AI.",
      "qs3.title": "Watch a project",
      "qs3.note": "Run in your project folder with Docker running. Choose a container or Compose project and press Enter.",
      "hero.github": "View on GitHub ↗",
      "provider.gemini": "Cloud · Google AI Studio key",
      "provider.ollama": "Local · Run ollama pull qwen2.5-coder:3b first. No API key.",
      "provider.openai": "Cloud · OpenAI API key and model access",
      "provider.openrouter": "Cloud · OpenRouter key and an available model ID",
      "privacy.title": "What leaves your machine?",
      "privacy.data": "Analysis can send logs, source excerpts, Git changes and container details to the selected provider. Masking can miss secrets. Limit access with --src and review prompts before sharing. Choose local Ollama to keep inference on your machine.",
      "privacy.control": "AI tools cannot edit code or restart containers. Restart requires your confirmation. Use --read-only to disable restarts, history writes and changes to .vigilignore. Cloud analysis can still run.",
      "privacy.link": "Read the security policy ↗",
      "links.shop": "Try the Docker example ↗",
      "links.help": "Troubleshooting ↗",
      "links.release": "Release notes · v1.3.1 ↗",
      "foot.top": "Back to top ↑"
    },
    tr: {
      "page.title": "vigil — Docker log takibi ve yapay zekâ ile kök neden analizi",
      "nav.story": "hikâye",
      "nav.demo": "demo",
      "nav.arch": "mimari",
      "nav.archShort": "mimari",
      "nav.keys": "kurulum",
      "hero.title1": "Docker loglarında kaybolma.",
      "hero.title2": "Kök nedeni gör.",
      "hero.sub": "Vigil tekrarlayan Docker hatalarını gruplar, kodu inceler ve kodlama asistanın için bir çözüm metni hazırlar. Log izlemek token harcamaz. Analiz için seçtiğin model kullanılır.",
      "hero.copy": "kopyala",
      "hero.ctaPrimary": "Hemen başla",
      "hero.ctaSecondary": "Filmi izle · 56 sn",
      "film.title": "Tanıtım filmi",
      "film.try": "Etkileşimli demo",
      "film.install": "Vigil’i kur",
      "film.sound": "Sesli izle",
      "film.replay": "Tekrar izle",
      "film.retry": "Video yüklenemedi · Tekrar dene",
      "tui.watching": "izliyor",
      "tui.incidents": "HATALAR",
      "tui.streamTitle": "AKIŞ",
      "tui.filterPh": "/ filtrele...",
      "tui.actFull": "tam",
      "tui.actCompact": "kısa",
      "tui.actPreview": "önizle",
      "tui.actAsk": "sor",
      "tui.kScroll": "kaydır",
      "tui.kPane": "panel",
      "tui.kZoom": "büyüt",
      "tui.kPrompt": "prompt",
      "tui.kRemove": "kaldır",
      "tui.kSvc": "servis",
      "tui.kLogs": "loglar",
      "tui.kHelp": "yardım",
      "tui.kClose": "kapat",
      "tui.kBack": "geri",
      "tui.kCopyFull": "tam kopyala",
      "tui.kCopyCompact": "kısa kopyala",
      "tui.restore": "demo hatalarını geri getir",
      "tui.readOnly": "salt-okunur AI araçları · gizli anahtar maskeleme aktif",
      "story.eyebrow": "adım adım akış",
      "story.title": "Docker hatasından <em>çözüm metnine.</em>",
      "ch1.idx": "01 / 04 — İZLE",
      "ch1.title": "Logları <em>token harcamadan</em> izle.",
      "ch1.body": "Vigil hataları yerel olarak algılar. Bir hata oluştuğunda otomatik analiz modeli çağırabilir.",
      "ch2.idx": "02 / 04 — TESPİT & TEKİLLEŞTİR",
      "ch2.title": "Dört hata, <em>tek kayıt.</em>",
      "ch2.body": "Tekrar sayacı ve bekleme süresi sayesinde aynı hata her denemede yeniden analiz edilmez.",
      "ch3.idx": "03 / 04 — İNCELE",
      "ch3.title": "Dosyaları değiştirmeden <em>kanıtları incele.</em>",
      "ch3.body": "Beş salt okunur araç kaynak kodunu, Git değişikliklerini, servis loglarını ve konteyner durumunu inceler.",
      "ch4.idx": "04 / 04 — DIŞA AKTAR",
      "ch4.title": "Teşhisi <em>editörüne taşı.</em>",
      "ch4.body": "[p] ile incele, [y] ile kopyala. Cursor, Claude Code veya Codex’e yapıştır ve önerilen değişiklikleri uygulamadan önce kontrol et.",
      "sc0.k1": "LLM Token",
      "sc0.k2": "Halka Tampon",
      "sc0.k3": "Salt-Okunur AI",
      "sc3.k1": "Tam Paket",
      "sc3.k2": "4 Satır Özet",
      "sc3.k3": "Otomatik Geçmiş",
      "demo.eyebrow": "canlı aksiyon",
      "demo.title": "Ödeme <em>neden başarısız oldu?</em>",
      "demo.tabFlow": "Terminal turu",
      "demo.tabCompare": "Önce / Sonra",
      "demo.beforeLabel": "ÖNCE · HAM DOCKER LOGLARI",
      "demo.afterLabel": "SONRA · VIGIL KÖK NEDEN & [y] PROMPT",
      "demo.mobBefore": "Ham Loglar",
      "demo.mobAfter": "vigil Teşhisi",
      "demo.afterDiag": "● TEŞHİS EDİLDİ · 3 SALT-OKUNUR ARAÇ · 685 TOKEN",
      "demo.afterHint": "→ [y] ile prompt’u kopyala, ardından editörüne yapıştır",
      "player.title": "VIGIL TUI · ÖRNEK VERİLER",
      "jump.launch": "0:00 Başlat",
      "jump.picker": "0:03 Seçim",
      "jump.watch": "0:07 İzleme",
      "jump.crash": "0:11 Çökme",
      "jump.fix": "0:15 Kök Neden",
      "jump.prompt": "0:21 [p] & [y]",
      "arch.eyebrow": "mimari plan",
      "arch.title": "Vigil verilerini <em>nasıl işler?</em>",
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
      "bp4.title": "Model sağlayıcını seç",
      "bp4.body": "Gemini AI Studio, yerel Ollama, OpenAI, OpenRouter.",
      "bp5.idx": "05 · HAFIZA",
      "bp5.title": "Oturum Geçmişi",
      "bp5.body": "Maskelenmiş Markdown raporlar .vigil/history/ altında.",
      "bp6.idx": "06 · YEREL İKİLİ",
      "bp6.title": "Çapraz Platform Go",
      "bp6.body": "Toast bildirimli ve WSL2 uyumlu tek Go ikili dosyası.",
      "keys.eyebrow": "hızlı kurulum & kontrol",
      "keys.title": "Üç komutla <em>izlemeye başla.</em>",
      "qs1.num": "ADIM 01",
      "qs2.num": "ADIM 02",
      "qs3.num": "ADIM 03",
      "qs1.title": "Vigil’i kur",
      "qs1.note": "Go 1.26+ kullan veya <a href=\"https://github.com/DuranGZR/Vigil/releases/tag/v1.3.1\">Windows x64 paketini indir</a>.",
      "qs2.title": "Modelini seç",
      "qs2.note": "Sağlayıcı anahtarını veya yerel Ollama’yı kullan. Yalnızca log izlemek için bu adımı atlayabilirsin.",
      "qs3.title": "Projeyi izle",
      "qs3.note": "Docker çalışırken proje klasöründe başlat. Konteyneri veya Compose projesini seçip Enter’a bas.",
      "hero.github": "GitHub’da incele ↗",
      "provider.gemini": "Bulut · Google AI Studio anahtarı",
      "provider.ollama": "Yerel · Önce ollama pull qwen2.5-coder:3b çalıştır. Anahtar gerekmez.",
      "provider.openai": "Bulut · OpenAI API anahtarı ve model erişimi",
      "provider.openrouter": "Bulut · OpenRouter anahtarı ve erişilebilir bir model kimliği",
      "privacy.title": "Bilgisayarından hangi veriler çıkar?",
      "privacy.data": "Analiz sırasında loglar, kod parçaları, Git değişiklikleri ve konteyner bilgileri seçtiğin sağlayıcıya gidebilir. Maskeleme bazı sırları kaçırabilir. Kapsamı --src ile sınırla ve metni paylaşmadan önce incele. Yerel analiz için Ollama’yı seç.",
      "privacy.control": "AI araçları kodu düzenleyemez veya konteynerleri yeniden başlatamaz. Yeniden başlatmak için onayın gerekir. --read-only geçmiş kaydını, .vigilignore değişikliklerini ve yeniden başlatmayı kapatır. Bulut analizi devam edebilir.",
      "privacy.link": "Güvenlik politikasını incele ↗",
      "links.shop": "Docker örneğini dene ↗",
      "links.help": "Sorun giderme ↗",
      "links.release": "Sürüm notları · v1.3.1 ↗",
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
      time: "10:02", first: "10:02:02", last: "10:02:15", analyzed: "10:02:18",
      spark: "·····▂·▃▃█",
      sparkSpike: true,
      initialState: "diagnosed",
      state: "diagnosed",
      tokens: 685,
      headline: "TypeError: Cannot read properties of undefined",
      loc: "…/app/src/orders.ts:42",
      headerLoc: "src/orders.ts:42",
      toolsMeta: "read_file · git_diff · docker_logs  —  685 tok",
      root: "When a cart has no promotion, cart.promo is undefined. Line 42 reads its discount without a guard.",
      evidence: [
        "src/orders.ts:42 dereferences cart.promo.discount without checking cart.promo",
        "The last diff removed the no-promo fallback."
      ],
      code: [
        ["39", "export function calculateTotal(cart: Cart) {", false],
        ["40", "  const subtotal = cart.items.reduce((s, i) => s + i.price, 0)", false],
        ["41", "  const shipping = subtotal > 500 ? 0 : 39", false],
        ["42", "  const due = subtotal + shipping - cart.promo.discount", true],
        ["43", "  return Math.max(0, due)", false],
        ["44", "}", false]
      ],
      fix: "Subtract (cart.promo?.discount ?? 0). Test both cart types.",
      verify: "npm test -- orders.spec.ts",
      rawError: `TypeError: Cannot read properties of undefined (reading 'discount')\n    at calculateTotal (/app/src/orders.ts:42:34)\n    at Layer.handle [as handle_request] (/app/node_modules/express/lib/router/layer.js:95:5)\n    at checkoutHandler (/app/src/routes/checkout.ts:19:18)`,
      followUp: {
        en: ["Could this hit guest checkout?", "Yes — optional chaining at orders.ts:42 protects both guest and promo-less carts."],
        tr: ["Bu misafir sepetini de etkiler mi?", "Evet — orders.ts:42 satırındaki optional chaining hem misafir hem promosyonsuz sepetleri korur."]
      },
      promptLines: [
        "- **Service:** `api` · **Severity:** `ERROR` · **Occurrences:** ×4 [SPIKE]",
        "- **Location:** `src/orders.ts:42` · **Related:** `src/routes/checkout.ts:19`",
        "- **Root Cause:** Line 42 assumes every cart has a promotion."
      ],
      fullPrompt: `# Fix Docker Runtime Error (detected by vigil)

- **Service:** \`api\`
- **Severity:** \`ERROR\`
- **Occurrences:** ×4 [SPIKE]
- **Location:** \`src/orders.ts:42\`
- **Related files:** \`src/routes/checkout.ts:19\`
- **Assessment:** Tool results and model evidence available
- **Tools requested:** read_file, git_diff, docker_logs
- **Error:** Checkout fails for carts without a promotion.

## Root Cause

When a cart has no promotion, cart.promo is undefined. Line 42 reads its discount without a guard.

## Evidence

- orders.ts:42 reads cart.promo.discount directly.
- The last diff removed the no-promo fallback.

## Code Context

\`\`\`text
File: src/orders.ts (lines 39-44)
      39 | export function calculateTotal(cart: Cart) {
      40 |   const subtotal = cart.items.reduce((s, i) => s + i.price, 0)
      41 |   const shipping = subtotal > 500 ? 0 : 39
>>>   42 |   const due = subtotal + shipping - cart.promo.discount
      43 |   return Math.max(0, due)
      44 | }
\`\`\`

## Recent Git Diff

\`\`\`diff
-  if (!cart.promo) return subtotal + shipping
\`\`\`

## Log Context & Stacktrace

\`\`\`text
[api] 10:02:11 INFO  POST /api/v1/checkout 200 18ms
[postgres] 10:02:13 WARN  connection pool at 85% (17/20)
---
TypeError: Cannot read properties of undefined (reading 'discount')
    at calculateTotal (/app/src/orders.ts:42:34)
    at checkoutHandler (/app/src/routes/checkout.ts:19:18)
\`\`\`

## Suggested Direction

Subtract (cart.promo?.discount ?? 0). Test both cart types.

## Fix & Verification Instructions

1. Implement the smallest clean fix that addresses the root cause (avoid unrelated refactors).
2. Add or update a targeted test covering this exact failure case.
3. Verify: npm test -- orders.spec.ts`,
      compactPrompt: `Fix api ERROR (×4) at src/orders.ts:42: TypeError reading 'discount'.\nRoot cause: orders.ts:42 assumes every cart has a promotion.\nFix: subtract (cart.promo?.discount ?? 0). Test both cart types.\nVerify: npm test -- orders.spec.ts`
    },
    {
      id: "postgres",
      svc: "postgres",
      sev: "fatal",
      dot: "sev-amber",
      count: "×1",
      time: "10:02", first: "10:02:15", last: "10:02:15", analyzed: "10:02:20",
      spark: "·········▂▅█",
      sparkSpike: true,
      initialState: "analyzing",
      state: "analyzing",
      tokens: 410,
      headline: "remaining connection slots are reserved for superuser",
      loc: "…/src/db/pool.ts:14",
      headerLoc: "src/db/pool.ts:14",
      toolsMeta: "read_file · docker_logs · docker_inspect  —  410 tok",
      root: "Concurrent /checkout retries exhausted the 20-slot pool because early-return paths never released clients back to pg.Pool.",
      evidence: [
        "postgres reports DETAIL: remaining connection slots are reserved for superuser",
        "src/db/pool.ts sets max: 20 with no idleTimeoutMillis or connectionTimeoutMillis"
      ],
      code: [
        ["12", "export const pool = new Pool({", false],
        ["13", "  connectionString: process.env.DATABASE_URL,", false],
        ["14", "  max: 20, // missing idleTimeoutMillis", true],
        ["15", "})", false]
      ],
      fix: "Set idleTimeoutMillis: 30000 and connectionTimeoutMillis: 5000 in src/db/pool.ts:14, and ensure client.release() runs inside finally blocks.",
      verify: "docker compose logs postgres --tail=50",
      rawError: `2026-12-30 10:02:15.212 UTC [42] FATAL:  remaining connection slots are reserved for non-replication superuser connections\nDETAIL:  20/20 client slots active (service=api, pool=default)\nHINT:  Check leaked clients or raise max_connections in postgresql.conf.`,
      followUp: {
        en: ["Should we raise max_connections first?", "Release leaked clients first and add idleTimeoutMillis; raising slots only delays saturation."],
        tr: ["Önce max_connections mı artırmalı?", "Önce sızan client'ları serbest bırakıp idleTimeoutMillis ekle; limit artırmak sadece tıkanmayı erteler."]
      },
      promptLines: [
        "- **Service:** `postgres` · **Severity:** `FATAL` · **Occurrences:** ×1",
        "- **Location:** `src/db/pool.ts:14`",
        "- **Error:** remaining connection slots are reserved for superuser connections"
      ],
      fullPrompt: `# Fix Docker FATAL Error (detected by vigil)\n- **Service:** \`postgres\`\n- **Location:** \`src/db/pool.ts:14\`\n- **Headline:** remaining connection slots are reserved for superuser`,
      compactPrompt: `Fix postgres FATAL at src/db/pool.ts:14: remaining connection slots are reserved for superuser.`
    },
    {
      id: "worker",
      svc: "worker",
      sev: "error",
      dot: "sev-crimson",
      count: "×2",
      time: "10:02", first: "10:02:09", last: "10:02:16", analyzed: "10:02:21",
      spark: "··▂··▂······",
      sparkSpike: false,
      initialState: "cooldown",
      state: "cooldown",
      tokens: 320,
      headline: "ETIMEDOUT connecting to smtp.mailtrap.io:587",
      loc: "cooldown active (42s left)",
      headerLoc: "src/mail/transport.ts:28",
      toolsMeta: "read_file · docker_inspect  —  320 tok",
      root: "Outbound SMTP connection to smtp.mailtrap.io:587 timed out inside a 5s socket window with no retry backoff.",
      evidence: [
        "node tcp socket timed out twice within 60s window",
        "src/mail/transport.ts:28 hardcodes port 587 and connectionTimeout: 5000"
      ],
      code: [
        ["26", "export const mailer = nodemailer.createTransport({", false],
        ["27", "  host: process.env.SMTP_HOST,", false],
        ["28", "  port: 587, connectionTimeout: 5000,", true],
        ["29", "})", false]
      ],
      fix: "Verify outbound firewall/DNS inside the worker container and add exponential backoff retries for transient ETIMEDOUT failures.",
      verify: "docker compose exec worker nc -zv smtp.mailtrap.io 587",
      rawError: `Error: Connection timeout (ETIMEDOUT)\n    at SMTPConnection._onTimeout (/app/node_modules/nodemailer/lib/smtp-connection/index.js:790:20)\n    at createTransport (/app/src/mail/transport.ts:28:18)\n    connecting to smtp.mailtrap.io:587 (cooldown active: 42s left)`,
      followUp: {
        en: ["Can retries run without blocking checkout?", "Yes — enqueue receipt emails in worker with max 3 attempts and exponential backoff."],
        tr: ["Yeniden denemeler ödeme akışını bloklamadan çalışır mı?", "Evet — makbuz maillerini worker kuyruğuna alıp en fazla 3 deneme ve üstel backoff ile çalıştır."]
      },
      promptLines: [
        "- **Service:** `worker` · **Severity:** `ERROR` · **Occurrences:** ×2 (cooldown)",
        "- **Location:** `src/mail/transport.ts:28`",
        "- **Error:** ETIMEDOUT connecting to smtp.mailtrap.io:587"
      ],
      fullPrompt: `# Fix Docker Error (detected by vigil)\n- **Service:** \`worker\`\n- **Headline:** ETIMEDOUT connecting to smtp.mailtrap.io:587`,
      compactPrompt: `Fix worker ETIMEDOUT to smtp.mailtrap.io:587; verify DNS/firewall and add retry backoff.`
    }
  ];

  const STREAM_LOGS = [
    { svc: "api", kind: "div", text: "──── api started 10:01:57 ────" },
    { svc: "api", kind: "info", text: "[api] 10:02:10 INFO  POST /api/v1/cart 200 11ms" },
    { svc: "worker", kind: "info", text: "[worker] 10:02:11 INFO  job.email_receipt queued id=984" },
    { svc: "api", kind: "info", text: "[api] 10:02:11 INFO  POST /api/v1/checkout 200 18ms" },
    { svc: "api", kind: "info", text: "[api] 10:02:12 INFO  GET /api/v1/catalog 200 6ms" },
    { svc: "postgres", kind: "warn", text: "[postgres] 10:02:13 WARN  connection pool at 85% (17/20)" },
    { svc: "api", kind: "err", text: "[api] 10:02:14 ERROR TypeError: Cannot read properties of undefined" },
    { svc: "api", kind: "err", text: "[api] 10:02:14     at calculateTotal (/app/src/orders.ts:42:34)" },
    { svc: "postgres", kind: "fatal", text: "[postgres] 10:02:15 FATAL remaining connection slots reserved" },
    { svc: "worker", kind: "err", text: "[worker] 10:02:16 ERROR ETIMEDOUT smtp.mailtrap.io:587" },
    { svc: "api", kind: "info", text: "[api] 10:02:17 INFO  GET /healthz 200 1ms" }
  ];

  const SPINNER_FRAMES = ["⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"];

  const KEYS = [
    { k: "y", lbl: "copy full", lblTr: "kopyala", en: ["Copy Full AI Fix Prompt", "Copies a redacted Markdown bundle with root cause, highlighted code snippet, git diff hint, context logs, and verification command.", "Cursor · Claude Code · Antigravity · Codex · OpenCode"], tr: ["Tam AI Fix Prompt Kopyala", "Kök neden, vurgulanan kod parçası, git diff ipucu, bağlam logları ve doğrulama komutunu içeren maskelenmiş Markdown paketini kopyalar.", "Cursor · Claude Code · Antigravity · Codex · OpenCode"] },
    { k: "Y", lbl: "compact", lblTr: "kısa", en: ["Copy Compact Prompt", "Copies a crisp 4-line summary prompt when you already have the file open in your editor.", "Shift+y → 4-line minimal prompt"], tr: ["Kısa Prompt Kopyala", "Dosya zaten editörde açıksa 4 satırlık özet çözüm prompt'unu panoya alır.", "Shift+y → 4 satırlık özet prompt"] },
    { k: "p", lbl: "preview", lblTr: "önizle", en: ["Toggle Prompt Preview", "Opens the full scrollable AI Fix Prompt inside the right panel with clean word-boundary wrapping.", "↑/↓ scroll · Esc close"], tr: ["Prompt Önizlemeyi Aç", "Tam AI Fix Prompt'u sağ panelde kelime sınırlarından temiz kırılmış şekilde kaydırılabilir açar.", "↑/↓ kaydır · Esc kapat"] },
    { k: "?", lbl: "follow-up", lblTr: "ek soru", en: ["Ask Follow-Up Question", "Opens an inline prompt to ask deeper questions about the selected incident using the same context.", "Example: Could this affect guest checkout?"], tr: ["Ek Soru Sor", "Seçili hata hakkında aynı bağlamı kullanarak anında ek soru sormanı sağlar.", "Örnek: Bu misafir sepetini de etkiler mi?"] },
    { k: "/", lbl: "filter", lblTr: "filtre", en: ["Live Incident Filter", "Filters incidents by service, error headline, or source file path in real time.", "Esc clears active filter"], tr: ["Canlı Hata Filtresi", "Hataları servis adı, mesaj veya dosya yoluna göre anlık olarak filtreler.", "Esc aktif filtreyi temizler"] },
    { k: "i", lbl: "ignore", lblTr: "yoksay", en: ["Ignore / Manage Muted", "Writes the selected error fingerprint to .vigilignore so noisy dev warnings stay silent. Press [u] anytime to view and unmute rules right inside the TUI.", "Supports sig:, re:, and substring · [u] manages rules"], tr: ["Yoksay / Susturmayı Yönet", "Seçili hata parmak izini .vigilignore dosyasına ekler. [u] tuşuyla susturulmuş kuralları doğrudan arayüzden görüp geri açabilirsin.", "sig:, re: ve düz metin · [u] ile yönet"] },
    { k: "d", lbl: "remove", lblTr: "kaldır", en: ["Remove / Undo", "Removes the selected incident and resets its cooldown without adding it to .vigilignore — if the bug recurs, vigil alerts fresh. Shift+D clears all.", "d remove · U undo last removal · D clear all"], tr: ["Kaldır / Geri al", "Seçili hatayı .vigilignore'a eklemeden listeden kaldırır ve cooldown'u sıfırlar; tekrar çıkarsa anında yakalar. Shift+D tümünü temizler.", "d kaldır · U son kaldırmayı geri al · D tümünü temizle"] },
    { k: "s", lbl: "service", lblTr: "servis", en: ["Cycle Service Filter", "Steps through all → each Compose service (e.g. backend, frontend, postgres) to isolate both incidents and live stream logs on one keypress.", "s cycle · Esc resets to all services"], tr: ["Servis Filtresi", "Tek tuşla tüm servisler → backend → frontend → postgres arasında geçiş yaparak hataları ve log akışını yalıtır.", "s geçiş yap · Esc tümüne dön"] },
    { k: "o", lbl: "open", lblTr: "editör", en: ["Open in Editor", "Jumps straight to the diagnosed file:line in Cursor or VS Code (or VIGIL_EDITOR). Translates container bind-mount paths automatically.", "o open file:line · VIGIL_EDITOR supported"], tr: ["Editörde Aç", "Teşhis edilen dosya:satır konumunu doğrudan Cursor veya VS Code (ya da VIGIL_EDITOR) içinde açar.", "o dosya:satır aç · VIGIL_EDITOR destekli"] },
    { k: "z", lbl: "zoom", lblTr: "büyüt", en: ["Zoom Single Pane", "Expands the focused pane full-screen (or double-click its title). Drag panel borders to resize, press ←/→ or Shift+Wheel to pan, and = to reset.", "z / DblClick zoom · Drag resize · H help"], tr: ["Tek Panel Büyüt", "Odaklı paneli tam ekran yapar (veya başlığına çift tıkla). Kenarları sürükleyip boyutlandır, ←/→ ile yana kaydır, = ile sıfırla.", "z / Çift tık büyüt · Sürükle boyutlandır · H yardım"] },
    { k: "x", lbl: "cancel", lblTr: "iptal", en: ["Cancel analysis", "Stop AI work for the selected incident. The log stream stays open.", "a · retry"], tr: ["Analizi iptal et", "Seçili hatanın analizini durdurur. Log akışı devam eder.", "a · tekrar dene"] },
    { k: "U", lbl: "undo", lblTr: "geri al", en: ["Undo removal", "Restore the last incident removed with d.", "Shift + u"], tr: ["Geri al", "d ile kaldırılan son hatayı geri getirir.", "Shift + u"] },
    { k: "h", lbl: "scan", lblTr: "tara", en: ["Scan recent logs", "Read up to 200 lines per container from the last five minutes. This can trigger AI calls.", "h · manual scan"], tr: ["Son logları tara", "Son beş dakikada her konteynerden en fazla 200 satır okur. AI çağrısı başlatabilir.", "h · elle tara"] },
    { k: "a", lbl: "retry", lblTr: "tekrarla", en: ["Analyze again", "Request a new analysis of the selected error.", "May use provider tokens"], tr: ["Tekrar analiz et", "Seçili hata için yeni bir analiz ister.", "Token kullanabilir"] },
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
    { at: 3, phase: { en: "00:03 · PICKER", tr: "00:03 · SEÇİM" }, en: "Find shop-api with /. Press Enter to finish searching and Enter again to watch.", tr: "/ ile shop-api’yi ara. Enter ile aramayı bitir, tekrar Enter ile izlemeye başla." },
    { at: 7, phase: { en: "00:07 · WATCHING", tr: "00:07 · İZLEME" }, en: "Healthy INFO and WARN logs stream live at zero LLM tokens until a real crash hits.", tr: "Sağlıklı INFO ve WARN logları gerçek bir hata düşene kadar sıfır token ile canlı akar." },
    { at: 11, phase: { en: "00:11 · CRASH & DEDUP", tr: "00:11 · ÇÖKME & DEDUP" }, en: "Repeated TypeError lines collapse into ×4 [SPIKE] while read-only tools investigate the source.", tr: "Tekrarlayan TypeError satırları ×4 [SPIKE] olarak katlanır; salt-okunur araçlar kodu inceler." },
    { at: 15, phase: { en: "00:15 · ROOT CAUSE", tr: "00:15 · KÖK NEDEN" }, en: "Line 42 in src/orders.ts is isolated with the exact root cause, evidence, and suggested fix (685 tok).", tr: "src/orders.ts:42 satırı kök neden, kanıt ve önerilen çözümle birlikte çıkarılır (685 tok)." },
    { at: 21, phase: { en: "00:21 · [p] PREVIEW & [y] COPY", tr: "00:21 · [p] ÖNİZLE & [y] KOPYALA" }, en: "Scroll the full Markdown AI Fix Prompt with [p]/[j] and copy it cleanly to your clipboard with [y].", tr: "[p]/[j] ile tam Markdown Fix Prompt'u incele ve [y] ile tek tuşla panoya kopyala." }
  ];

  let lang = localStorage.getItem("vigil-lang") || "en";
  let selectedId = "api";
  let previewOpen = false;
  let followUpOpen = false;
  let helpOpen = false;
  let filterQuery = "";
  let serviceFilter = "";
  let focusedPane = "incidents";
  let zoomed = false;
  let spinnerIdx = 0;
  const removedIds = new Set();
  let lastRemoved = "";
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
    updateProviderNote();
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

  async function copyText(text, btn, labelNode) {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      if (!btn) {
        flashTUI(lang === "tr" ? "Panoya erişilemedi" : "Clipboard unavailable", false);
        tuiFlash.classList.add("is-err");
        return false;
      }
      const target = btn.dataset.copyTarget ? document.getElementById(btn.dataset.copyTarget) : installCmd;
      window.getSelection().selectAllChildren(target);
      if (labelNode) labelNode.textContent = "Ctrl/Cmd+C";
      return false;
    }
    if (btn) {
      btn.classList.add("copied");
      const old = labelNode ? I18N[lang]["hero.copy"] : "";
      if (labelNode) labelNode.textContent = lang === "tr" ? "kopyalandı" : "copied";
      setTimeout(() => {
        btn.classList.remove("copied");
        if (labelNode) labelNode.textContent = old;
      }, 1500);
    }
    return true;
  }
  copyInstallBtn.addEventListener("click", () => {
    copyText(installCmd.textContent, copyInstallBtn, copyInstallBtn.querySelector("span"));
  });

  // ---------- Interactive Hero v1.3.1 3-Pane Obsidian Minimal TUI ----------
  const tuiWorkspace = document.getElementById("tuiWorkspace");
  const tuiLeftCol = tuiWorkspace.querySelector(".tui-left");
  const paneIncidents = document.getElementById("paneIncidents");
  const paneStream = document.getElementById("paneStream");
  const paneDiagnosis = document.getElementById("paneDiagnosis");
  const tuiSplitV = document.getElementById("tuiSplitV");
  const tuiSplitH = document.getElementById("tuiSplitH");
  const incContainer = document.getElementById("tuiIncidents");
  const incCount = document.getElementById("incCount");
  const incSvcBadge = document.getElementById("incSvcBadge");
  const streamEl = document.getElementById("tuiStream");
  const streamState = document.getElementById("streamState");
  const streamSvcBadge = document.getElementById("streamSvcBadge");
  const diagBody = document.getElementById("tuiDiagBody");
  const diagHeader = document.getElementById("diagPanelHeader");
  const diagMeta = document.getElementById("diagPanelMeta");
  const tuiPromptSection = document.getElementById("tuiPromptSection");
  const tuiPromptPreview = document.getElementById("tuiPromptPreview");
  const tuiPromptCopied = document.getElementById("tuiPromptCopied");
  const tuiStatus = document.getElementById("tuiStatus");
  const tuiFlash = document.getElementById("tuiFlash");
  const hdrErrCount = document.getElementById("hdrErrCount");
  const hdrTokCount = document.getElementById("hdrTokCount");
  const tuiFilter = document.getElementById("tuiFilter");
  const btnPreview = document.getElementById("btnPreview");
  const btnFollowUp = document.getElementById("btnFollowUp");
  const tuiFooterKeys = document.getElementById("tuiFooterKeys");
  const SERVICE_ORDER = ["", "api", "postgres", "worker"];
  let flashTimer;
  let flashCopied = false;
  let streamPinnedBottom = true;
  let streamProgrammaticScroll = false;

  function flashTUI(msg, isCopied) {
    tuiFlash.textContent = msg;
    tuiFlash.classList.remove("is-err");
    tuiFlash.classList.add("show");
    flashCopied = Boolean(isCopied);
    if (tuiPromptCopied) {
      tuiPromptCopied.textContent = isCopied ? (lang === "tr" ? "✓ kopyalandı" : "✓ copied") : "";
      tuiPromptCopied.classList.toggle("show", Boolean(isCopied));
    }
    clearTimeout(flashTimer);
    flashTimer = setTimeout(() => {
      tuiFlash.classList.remove("show");
      flashCopied = false;
      if (tuiPromptCopied) tuiPromptCopied.classList.remove("show");
    }, 2000);
  }

  function activeIncidents() {
    return INCIDENTS.filter((i) => !removedIds.has(i.id));
  }

  function filteredIncidents() {
    const q = filterQuery.trim().toLowerCase();
    return activeIncidents().filter((i) => {
      if (serviceFilter && i.svc !== serviceFilter) return false;
      if (!q) return true;
      return i.svc.toLowerCase().includes(q) ||
        i.headline.toLowerCase().includes(q) ||
        i.loc.toLowerCase().includes(q);
    });
  }

  function visibleStreamLogs() {
    const q = filterQuery.trim().toLowerCase();
    return STREAM_LOGS.filter((ln) => {
      if (serviceFilter && ln.svc !== serviceFilter) return false;
      if (q && ln.kind !== "div" && !ln.text.toLowerCase().includes(q)) return false;
      return true;
    });
  }

  function renderStream() {
    const list = visibleStreamLogs();
    streamSvcBadge.textContent = serviceFilter ? ` · [${serviceFilter}]` : "";
    streamEl.innerHTML = list.map((ln) => {
      if (ln.kind === "div") return `<div class="ln ln-div">${escapeHTML(ln.text)}</div>`;
      if (ln.kind === "warn") return `<div class="ln ln-warn">${escapeHTML(ln.text)}</div>`;
      if (ln.kind === "err") return `<div class="ln ln-err">${escapeHTML(ln.text)}</div>`;
      if (ln.kind === "fatal") return `<div class="ln ln-fatal">${escapeHTML(ln.text)}</div>`;
      const m = ln.text.match(/^(\[[^\]]+\])(.*)$/);
      if (m) return `<div class="ln"><span class="ln-svc">${escapeHTML(m[1])}</span>${escapeHTML(m[2])}</div>`;
      return `<div class="ln">${escapeHTML(ln.text)}</div>`;
    }).join("") || `<div class="ln">${lang === "tr" ? "filtreyle eşleşen log yok" : "no log lines match filter"}</div>`;
    if (streamPinnedBottom) {
      streamProgrammaticScroll = true;
      streamEl.scrollTop = streamEl.scrollHeight;
      requestAnimationFrame(() => { streamProgrammaticScroll = false; });
    }
    updateStreamScrollState();
  }

  function updateStreamScrollState() {
    const dist = Math.max(0, streamEl.scrollHeight - streamEl.clientHeight - streamEl.scrollTop);
    if (!streamProgrammaticScroll) streamPinnedBottom = dist <= 8;
    if (dist > 8 && !streamPinnedBottom) {
      const approxLines = Math.max(1, Math.round(dist / 16));
      streamState.textContent = lang === "tr" ? `duraklatıldı ↑${approxLines}` : `paused ↑${approxLines}`;
      streamState.style.color = "#d97706";
    } else {
      streamState.textContent = lang === "tr" ? "canlı" : "live";
      streamState.style.color = "";
    }
  }
  streamEl.addEventListener("scroll", updateStreamScrollState, { passive: true });

  function setFocusPane(pane) {
    focusedPane = pane;
    syncPaneChrome();
  }

  function syncPaneChrome() {
    const map = { incidents: paneIncidents, stream: paneStream, diagnosis: paneDiagnosis };
    Object.entries(map).forEach(([k, el]) => {
      const isF = k === focusedPane;
      el.classList.toggle("is-focused", isF);
      const zb = el.querySelector(".tui-zoom-badge");
      if (zb) zb.textContent = zoomed && isF ? (lang === "tr" ? "büyütüldü" : "zoomed") : "";
    });
    tuiWorkspace.classList.toggle("is-zoomed", zoomed);
    tuiLeftCol.classList.toggle("all-hidden", zoomed && focusedPane === "diagnosis");
  }

  function toggleZoom(pane) {
    if (pane) focusedPane = pane;
    zoomed = !zoomed;
    syncPaneChrome();
  }

  function renderFooterKeys() {
    const d = I18N[lang];
    let items;
    if (helpOpen) {
      items = [["H/esc", d["tui.kClose"]]];
    } else if (previewOpen) {
      items = [
        ["y", d["tui.kCopyFull"]],
        ["Y", d["tui.kCopyCompact"]],
        ["p/esc", d["tui.kBack"]],
        ["z", d["tui.kZoom"]]
      ];
    } else {
      items = [
        ["↑/↓", d["tui.kScroll"]],
        ["←/→", d["tui.kPane"]],
        ["z", d["tui.kZoom"]],
        ["y/Y", d["tui.kPrompt"]],
        ["p", d["tui.actPreview"]],
        ["?", d["tui.actAsk"]],
        ["d", d["tui.kRemove"]],
        ["U", lang === "tr" ? "geri al" : "undo"],
        ["x", lang === "tr" ? "AI iptal" : "cancel AI"],
        ["s", d["tui.kSvc"]],
        ["l", d["tui.kLogs"]],
        ["H", d["tui.kHelp"]]
      ];
    }
    tuiFooterKeys.innerHTML = items.map(([k, lbl]) =>
      `<button type="button" data-tui-action="${escapeHTML(k)}"><span>${escapeHTML(k)}</span> ${escapeHTML(lbl)}</button>`
    ).join("");
    tuiFooterKeys.querySelectorAll("button").forEach((btn) => {
      btn.addEventListener("click", () => {
        handleTUIAction(btn.dataset.tuiAction);
        heroCockpit.focus({ preventScroll: true });
      });
    });
  }

  function handleTUIAction(a) {
    if (a === "↑/↓") {
      const list = filteredIncidents();
      if (!list.length) return;
      const idx = list.findIndex((i) => i.id === selectedId);
      selectedId = list[(idx + 1) % list.length].id;
      previewOpen = false;
      helpOpen = false;
      renderCockpit();
    } else if (a === "←/→") {
      const order = ["incidents", "stream", "diagnosis"];
      setFocusPane(order[(order.indexOf(focusedPane) + 1) % order.length]);
    } else if (a === "z") {
      toggleZoom();
    } else if (a === "y/Y" || a === "y") {
      document.getElementById("btnCopyFull").click();
    } else if (a === "Y") {
      document.getElementById("btnCopyCompact").click();
    } else if (a === "p" || a === "p/esc") {
      btnPreview.click();
    } else if (a === "?") {
      btnFollowUp.click();
    } else if (a === "d") {
      removeSelected();
    } else if (a === "U" && lastRemoved) {
      removedIds.delete(lastRemoved);
      selectedId = lastRemoved;
      lastRemoved = "";
      previewOpen = false;
      renderCockpit();
    } else if (a === "x") {
      const cur = filteredIncidents().find((i) => i.id === selectedId);
      if (cur?.state !== "analyzing") return;
      cur.state = "cancelled";
      renderCockpit();
    } else if (a === "s") {
      cycleServiceFilter();
    } else if (a === "l") {
      copyVisibleLogs();
    } else if (a === "H" || a === "H/esc") {
      helpOpen = !helpOpen;
      previewOpen = false;
      focusedPane = "diagnosis";
      renderCockpit();
    }
  }

  function removeSelected() {
    const list = filteredIncidents();
    if (!list.length) return;
    lastRemoved = selectedId;
    removedIds.add(selectedId);
    const remaining = filteredIncidents();
    selectedId = remaining.length ? remaining[0].id : "";
    previewOpen = false;
    flashTUI(lang === "tr" ? "kaldırıldı · U geri al" : "removed · U undo", false);
    renderCockpit();
  }

  function restoreDemoIncidents() {
    removedIds.clear();
    lastRemoved = "";
    INCIDENTS.forEach((inc) => { inc.state = inc.initialState; });
    serviceFilter = "";
    filterQuery = "";
    tuiFilter.value = "";
    selectedId = "api";
    previewOpen = false;
    helpOpen = false;
    renderCockpit();
  }

  function cycleServiceFilter() {
    const idx = SERVICE_ORDER.indexOf(serviceFilter);
    serviceFilter = SERVICE_ORDER[(idx + 1) % SERVICE_ORDER.length];
    flashTUI(serviceFilter ? `filter: [${serviceFilter}]` : (lang === "tr" ? "tüm servisler" : "all services"), false);
    renderCockpit();
  }

  async function copyVisibleLogs() {
    const txt = visibleStreamLogs().map((l) => l.text).join("\n");
    if (!txt || !await copyText(txt)) return;
    flashTUI(lang === "tr" ? "✓ akış logları kopyalandı" : "✓ copied stream logs", false);
  }

  function analyzeIncident(inc) {
    if (!inc) return;
    inc.state = "diagnosed";
    flashTUI(lang === "tr" ? "✓ salt-okunur araçlarla analiz edildi" : "✓ analyzed with read-only tools", false);
    renderCockpit();
  }

  function renderHelpView() {
    const secs = lang === "tr" ? [
      ["PROMPT & İNCELEME", [["y / Y", "tam / kısa AI Fix Prompt kopyala"], ["p", "kaydırılabilir prompt önizlemesi"], ["?", "seçili hataya ek soru sor"], ["a", "cooldown atla & şimdi analiz et"], ["l", "görünür akış loglarını kopyala"]]],
      ["AYIKLAMA & FİLTRE", [["d / U", "kaldır / geri al"], ["x", "analizi iptal et"], ["s", "servis filtresi (tümü → servis)"], ["/", "canlı metin filtresi (Esc temizler)"]]],
      ["YERLEŞİM & MOUSE", [["←/→", "odaklı paneli değiştir"], ["Sürükle", "bölme çizgilerini boyutlandır (= sıfırla)"], ["z / Çift tık", "tek panel büyüt (Esc geri döner)"], ["H / Esc", "bu yardımı aç / kapat"]]]
    ] : [
      ["PROMPTS & INVESTIGATION", [["y / Y", "copy full / compact AI Fix Prompt"], ["p", "open scrollable prompt preview"], ["?", "ask inline follow-up question"], ["a", "force analyze (bypass cooldown)"], ["l", "copy visible stream logs (redacted)"]]],
      ["TRIAGE & FILTERING", [["d / U", "remove / undo"], ["x", "cancel analysis"], ["s", "cycle service filter (all → svc)"], ["/", "live text filter (Esc clears)"]]],
      ["LAYOUT & MOUSE", [["←/→", "switch focused pane"], ["Drag border", "resize splitters (= resets)"], ["z / DblClick", "zoom single pane (Esc restores)"], ["H / Esc", "toggle this shortcut guide"]]]
    ];
    return secs.map(([title, rows]) => `
      <div class="diag-help-sec">
        <div class="diag-heading">${title}</div>
        ${rows.map(([k, desc]) => `<div class="diag-help-row"><span class="hk">${escapeHTML(k)}</span><span class="hd">${escapeHTML(desc)}</span></div>`).join("")}
      </div>
    `).join("");
  }

  function renderCockpit() {
    const allActive = activeIncidents();
    const list = filteredIncidents();
    const analyzingAny = allActive.some((i) => i.state === "analyzing");
    const totalTok = INCIDENTS.filter((i) => i.state === "diagnosed").reduce((s, i) => s + i.tokens, 0);

    hdrErrCount.textContent = String(allActive.length);
    hdrTokCount.textContent = `${totalTok} tok`;
    incCount.textContent = filterQuery || serviceFilter ? `${list.length}/${allActive.length}` : String(list.length);
    incSvcBadge.textContent = serviceFilter ? ` · [${serviceFilter}]` : "";

    if (analyzingAny) {
      tuiStatus.innerHTML = `<span class="diag-spinner" style="margin-right:0;">${SPINNER_FRAMES[spinnerIdx % SPINNER_FRAMES.length]}</span><span>${lang === "tr" ? "inceliyor" : "analyzing"}</span>`;
    } else {
      tuiStatus.innerHTML = `<span class="dot-emerald"></span><span>${I18N[lang]["tui.watching"]}</span>`;
    }

    if (list.length > 0 && !list.some((i) => i.id === selectedId)) {
      selectedId = list[0].id;
    }

    if (!allActive.length) {
      incContainer.innerHTML = `
        <div class="tui-empty-box">
          <div><span class="ok">●</span> <span class="sec">${lang === "tr" ? "hata tespit edilmedi" : "no errors detected"}</span></div>
          <div>${lang === "tr" ? "yeni olaylar bekleniyor" : "waiting for new events"}</div>
          <button type="button" class="tui-restore-btn" id="btnRestoreDemo">${I18N[lang]["tui.restore"]}</button>
        </div>`;
      const rb = document.getElementById("btnRestoreDemo");
      if (rb) rb.addEventListener("click", restoreDemoIncidents);
    } else if (!list.length) {
      incContainer.innerHTML = `<div class="tui-empty-box">${lang === "tr"
        ? `"${escapeHTML(filterQuery || serviceFilter)}" ile eşleşen hata yok`
        : `no incidents match "${escapeHTML(filterQuery || serviceFilter)}"`}</div>`;
    } else {
      incContainer.innerHTML = list.map((inc) => {
        let stateHTML = "";
        if (inc.state === "analyzing") stateHTML = `<span class="inc-state-amber">· analyzing</span>`;
        else if (inc.state === "cooldown") stateHTML = `<span class="inc-state-dim">· paused</span>`;
        else if (inc.state === "cancelled") stateHTML = `<span class="inc-state-dim">· cancelled</span>`;
        return `
        <button type="button" class="inc-item ${inc.id === selectedId ? "active" : ""}" data-inc="${inc.id}">
          <div class="inc-meta">
            <span class="inc-meta-l">
              <span class="sev-dot ${inc.dot}"></span>
              <span class="inc-svc">${inc.svc}</span>
              <span class="inc-sev">${inc.sev}</span>
              <span>${inc.count}</span>
              <span class="inc-time">${inc.time}</span>
              ${stateHTML}
            </span>
            <span class="inc-spark ${inc.sparkSpike ? "spike" : "calm"}">${inc.spark}</span>
          </div>
          <div class="inc-headline">${escapeHTML(inc.headline)}</div>
          <div class="inc-loc">${escapeHTML(inc.loc)}</div>
        </button>`;
      }).join("");
    }

    incContainer.querySelectorAll(".inc-item").forEach((el) => {
      el.addEventListener("click", () => {
        selectedId = el.dataset.inc;
        previewOpen = false;
        helpOpen = false;
        renderCockpit();
        heroCockpit.focus({ preventScroll: true });
      });
    });

    const cur = list.find((i) => i.id === selectedId);
    const ready = cur?.state === "diagnosed";
    diagBody.scrollTop = 0;
    if (!ready) previewOpen = followUpOpen = false;
    btnPreview.disabled = btnFollowUp.disabled = !ready;
    renderStream();
    syncPaneChrome();
    renderFooterKeys();

    btnPreview.classList.toggle("active", previewOpen);
    btnFollowUp.classList.toggle("active", followUpOpen);

    if (helpOpen) {
      diagHeader.innerHTML = lang === "tr" ? "KISAYOLLAR &amp; MOUSE" : "SHORTCUTS &amp; MOUSE";
      diagMeta.textContent = "H / Esc";
      tuiPromptSection.style.display = "none";
      diagBody.innerHTML = renderHelpView();
      return;
    }

    if (!cur && allActive.length) {
      diagHeader.textContent = lang === "tr" ? "TEŞHİS" : "DIAGNOSIS";
      diagMeta.textContent = "";
      tuiPromptSection.style.display = "none";
      diagBody.textContent = lang === "tr" ? "Eşleşme yok. Filtreyi değiştir." : "No matches. Adjust the filter.";
      return;
    }
    if (!cur) {
      diagHeader.textContent = lang === "tr" ? "TEŞHİS" : "DIAGNOSIS";
      diagMeta.textContent = "";
      tuiPromptSection.style.display = "none";
      diagBody.innerHTML = `
        <div class="tui-empty-box">
          <div class="sec" style="margin-bottom:10px;">${lang === "tr" ? "Bir hata, çökme veya OOM olayı bekleniyor." : "Waiting for an error, crash, or OOM event."}</div>
          <div>01 &nbsp;assemble stacktrace &amp; deduplicate spam</div>
          <div>02 &nbsp;inspect source code, git diff &amp; sibling logs</div>
          <div>03 &nbsp;prepare copy-ready [y] AI Fix Prompt</div>
          <div>04 &nbsp;send quiet desktop toast notification</div>
        </div>`;
      return;
    }

    if (previewOpen) {
      diagHeader.textContent = lang === "tr" ? "TAM AI FIX PROMPT" : "FULL AI FIX PROMPT";
      diagMeta.textContent = lang === "tr" ? "maskelendi · markdown" : "redacted · markdown";
      tuiPromptSection.style.display = "";
      tuiPromptPreview.innerHTML = cur.promptLines.map((l) => `<div>${escapeHTML(l)}</div>`).join("");
      diagBody.innerHTML = `<pre class="diag-pre">${escapeHTML(cur.fullPrompt)}</pre>`;
      return;
    }

    const titleBase = lang === "tr" ? "TEŞHİS" : "DIAGNOSIS";
    diagHeader.innerHTML = `${titleBase} <span class="tui-dim">·</span> <span>${escapeHTML(cur.headerLoc)}</span> <span class="tui-dim">·</span> <span class="sev-dot ${cur.dot}" style="vertical-align:middle;"></span> <span class="tui-dim" style="font-weight:400;">${escapeHTML(cur.sev)}</span>`;
    diagMeta.textContent = zoomed && focusedPane === "diagnosis" ? (lang === "tr" ? "büyütüldü" : "zoomed") : "";
    tuiPromptSection.style.display = ready ? "" : "none";
    tuiPromptPreview.innerHTML = cur.promptLines.map((l) => `<div>${escapeHTML(l)}</div>`).join("");

    const timing = `<div class="diag-tools-meta">${lang === "tr" ? "İlk" : "First"} ${cur.first} · ${lang === "tr" ? "son" : "last"} ${cur.last} · ${cur.count}</div>`;
    if (cur.state === "analyzing") {
      diagBody.innerHTML = `
        ${timing}
        <div class="diag-analyzing"><span class="diag-spinner" id="diagLiveSpinner">${SPINNER_FRAMES[spinnerIdx % SPINNER_FRAMES.length]}</span>${lang === "tr" ? "salt-okunur araçlarla inceleniyor..." : "investigating with read-only tools..."}</div>
        <div class="diag-paused-note">read_file · search_code · git_diff · docker_logs</div>
        <div class="diag-heading" style="margin-top:14px;">${lang === "tr" ? "HAM HATA" : "RAW ERROR"}</div>
        <pre class="diag-raw">${escapeHTML(cur.rawError)}</pre>
        <button type="button" class="diag-paused-btn" id="btnCancelAnalyze">${lang === "tr" ? "analizi iptal et (x)" : "cancel analysis (x)"}</button>
        <button type="button" class="diag-paused-btn" id="btnForceAnalyze">${lang === "tr" ? "şimdi teşhis sonucunu göster (a)" : "show completed diagnosis now (a)"}</button>
      `;
      document.getElementById("btnCancelAnalyze").addEventListener("click", () => handleTUIAction("x"));
      document.getElementById("btnForceAnalyze").addEventListener("click", () => analyzeIncident(cur));
      return;
    }

    if (cur.state === "cooldown" || cur.state === "cancelled") {
      const note = cur.state === "cancelled"
        ? (lang === "tr" ? "Analiz iptal edildi" : "Analysis cancelled")
        : (lang === "tr" ? "Otomatik analiz duraklatıldı (42s)" : "Automatic analysis paused (42s)");
      diagBody.innerHTML = `
        ${timing}
        <div class="diag-paused-note">● ${note}</div>
        <button type="button" class="diag-paused-btn" id="btnForceAnalyze">${lang === "tr" ? "şimdi incelemek için a tuşuna bas" : "press a to investigate now"}</button>
        <div class="diag-heading" style="margin-top:14px;">${lang === "tr" ? "HAM HATA" : "RAW ERROR"}</div>
        <pre class="diag-raw">${escapeHTML(cur.rawError)}</pre>
      `;
      const fa = document.getElementById("btnForceAnalyze");
      if (fa) fa.addEventListener("click", () => analyzeIncident(cur));
      return;
    }

    const codeRows = cur.code.map(([g, line, hit]) =>
      `<div class="cl ${hit ? "hit" : ""}"><span class="lnum">${g}</span><span>${escapeHTML(line)}</span></div>`
    ).join("");
    const evRows = (cur.evidence || []).map((ev) =>
      `<div class="diag-evidence"><span class="dash">–</span>${escapeHTML(ev)}</div>`
    ).join("");
    const fuPair = cur.followUp ? cur.followUp[lang] : ["", ""];
    const fu = followUpOpen ? `
      <div class="tui-followup">
        <div class="diag-heading" style="margin-top:0;">${lang === "tr" ? "EK SORU" : "FOLLOW-UP"}</div>
        <div class="qa"><strong>${lang === "tr" ? "sen" : "you"}</strong>${escapeHTML(fuPair[0])}</div>
        <div class="qa"><strong class="v">vigil</strong>${escapeHTML(fuPair[1])}</div>
      </div>` : "";
    diagBody.innerHTML = `
      ${timing}
      <div class="diag-assessment">${lang === "tr" ? "Araç sonuçları ve model kanıtları mevcut" : "Tool results and model evidence available"}</div>
      <div class="diag-tools-meta">${lang === "tr" ? "Analiz" : "Analysis"} ${cur.analyzed} · ${escapeHTML(cur.toolsMeta)}</div>
      <div class="diag-heading">${lang === "tr" ? "KÖK NEDEN" : "ROOT CAUSE"}</div>
      <div class="diag-root-strong">${escapeHTML(cur.root)}</div>
      <div class="diag-heading">${lang === "tr" ? "KOD" : "CODE"}</div>
      <div class="diag-code-plain">${codeRows}</div>
      ${evRows ? `<div class="diag-heading">${lang === "tr" ? "KANITLAR" : "EVIDENCE"}</div>${evRows}` : ""}
      <div class="diag-heading">${lang === "tr" ? "ÖNERİLEN ÇÖZÜM" : "SUGGESTED FIX"}</div>
      <div class="diag-fix">${escapeHTML(cur.fix)}</div>
      ${cur.verify ? `<div class="diag-heading">${lang === "tr" ? "DOĞRULA" : "VERIFY"}</div><div class="diag-verify">$ ${escapeHTML(cur.verify)}</div>` : ""}
      ${fu}
    `;
  }

  function escapeHTML(s) {
    return String(s).replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
  }

  // Click pane to focus; double-click pane header to zoom
  [[paneIncidents, "incidents"], [paneStream, "stream"], [paneDiagnosis, "diagnosis"]].forEach(([el, name]) => {
    el.addEventListener("pointerdown", () => {
      if (focusedPane !== name) setFocusPane(name);
    });
    const head = el.querySelector(".tui-pane-head");
    if (head) {
      head.addEventListener("dblclick", (e) => {
        if (e.target && e.target.tagName === "INPUT") return;
        toggleZoom(name);
      });
    }
  });

  // Draggable vertical & horizontal splitters
  function attachSplitter(handle, mode) {
    handle.addEventListener("dblclick", () => {
      tuiWorkspace.style.removeProperty("--tui-left");
      tuiWorkspace.style.removeProperty("--tui-inc");
    });
    handle.addEventListener("pointerdown", (e) => {
      if (zoomed || window.innerWidth <= 1024) return;
      e.preventDefault();
      handle.setPointerCapture(e.pointerId);
      const cls = mode === "v" ? "dragging-v" : "dragging-h";
      tuiWorkspace.classList.add(cls);
      const onMove = (ev) => {
        if (mode === "v") {
          const r = tuiWorkspace.getBoundingClientRect();
          const pct = Math.min(64, Math.max(24, ((ev.clientX - r.left) / r.width) * 100));
          tuiWorkspace.style.setProperty("--tui-left", `${pct.toFixed(1)}%`);
        } else {
          const r = tuiLeftCol.getBoundingClientRect();
          const pct = Math.min(78, Math.max(30, ((ev.clientY - r.top) / r.height) * 100));
          tuiWorkspace.style.setProperty("--tui-inc", `${pct.toFixed(1)}%`);
        }
      };
      const onUp = () => {
        tuiWorkspace.classList.remove(cls);
        handle.removeEventListener("pointermove", onMove);
        handle.removeEventListener("pointerup", onUp);
        handle.removeEventListener("pointercancel", onUp);
      };
      handle.addEventListener("pointermove", onMove);
      handle.addEventListener("pointerup", onUp);
      handle.addEventListener("pointercancel", onUp);
    });
  }
  attachSplitter(tuiSplitV, "v");
  attachSplitter(tuiSplitH, "h");

  // The short muted preview and the full film never preload together.
  const film = document.getElementById("film");
  const filmPanel = document.getElementById("filmPanel");
  const filmPlay = document.getElementById("filmPlay");
  const filmEnd = document.getElementById("filmEnd");
  const showFilm = document.getElementById("showFilm");
  const showTerminal = document.getElementById("showTerminal");
  const limitedData = () => navigator.connection?.saveData ||
    ["slow-2g", "2g", "3g"].includes(navigator.connection?.effectiveType);

  function selectTerminal(active) {
    if (active) film.pause();
    filmPanel.hidden = active;
    heroCockpitEl.hidden = !active;
    showFilm.setAttribute("aria-pressed", String(!active));
    showTerminal.setAttribute("aria-pressed", String(active));
  }

  function playFilm() {
    selectTerminal(false);
    filmEnd.hidden = true;
    filmPlay.hidden = true;
    if (!film.controls || film.error) {
      const lite = limitedData() && film.canPlayType('video/webm; codecs="vp9, opus"');
      const small = limitedData() || window.matchMedia("(max-width: 800px)").matches;
      film.src = "assets/" + (lite ? "film-lite.webm" : small ? "film-720.mp4" : "film-1080.mp4");
      film.controls = true;
      film.muted = false;
    }
    film.focus({ preventScroll: true });
    film.play().catch(() => {
      if (film.error) filmPlay.hidden = false;
    });
  }

  showFilm.addEventListener("click", () => selectTerminal(false));
  showTerminal.addEventListener("click", () => selectTerminal(true));
  document.getElementById("filmTry").addEventListener("click", () => {
    selectTerminal(true);
    heroCockpitEl.focus({ preventScroll: true });
  });
  document.getElementById("watchFilm").addEventListener("click", () => {
    playFilm();
    film.scrollIntoView({ block: "center", behavior: prefersReduced() ? "instant" : "smooth" });
  });
  filmPlay.addEventListener("click", playFilm);
  const replay = document.getElementById("filmReplay");
  replay.addEventListener("click", playFilm);
  film.addEventListener("ended", () => {
    if (!film.controls) return;
    filmEnd.hidden = false;
    if (document.activeElement === film) replay.focus({ preventScroll: true });
  });
  film.addEventListener("error", () => {
    if (!film.controls) return;
    filmPlay.hidden = false;
    const label = document.getElementById("filmLabel");
    label.dataset.i18n = "film.retry";
    label.textContent = I18N[lang]["film.retry"];
  });
  const filmObserver = new IntersectionObserver(([entry]) => {
    if (!entry.isIntersecting) {
      film.pause();
    } else if (entry.intersectionRatio >= 0.35 && !film.src && !prefersReduced() && !limitedData()) {
      film.src = "assets/teaser.mp4";
      film.play().catch(() => {}); // The poster and play button still work without autoplay.
    }
  }, { threshold: [0, 0.35] });
  filmObserver.observe(film);
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) film.pause();
  });

  // Live Braille spinner tick when analyzing incident is visible
  setInterval(() => {
    if (heroCockpitEl.hidden || prefersReduced()) return;
    if (!activeIncidents().some((i) => i.state === "analyzing")) return;
    spinnerIdx = (spinnerIdx + 1) % SPINNER_FRAMES.length;
    const f = SPINNER_FRAMES[spinnerIdx];
    const sp = document.getElementById("diagLiveSpinner");
    if (sp) sp.textContent = f;
    const hdrSp = tuiStatus.querySelector(".diag-spinner");
    if (hdrSp) hdrSp.textContent = f;
  }, 110);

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
  document.getElementById("btnCopyFull").addEventListener("click", async () => {
    const cur = filteredIncidents().find((i) => i.id === selectedId && i.state === "diagnosed");
    if (!cur) return;
    if (!await copyText(cur.fullPrompt)) return;
    if (previewOpen && selectedId === cur.id) {
      previewOpen = false;
      renderCockpit();
    }
    flashTUI(lang === "tr" ? "✓ tam prompt panoya kopyalandı" : "✓ copied full prompt", true);
  });
  document.getElementById("btnCopyCompact").addEventListener("click", async () => {
    const cur = filteredIncidents().find((i) => i.id === selectedId && i.state === "diagnosed");
    if (!cur) return;
    if (!await copyText(cur.compactPrompt)) return;
    if (previewOpen && selectedId === cur.id) {
      previewOpen = false;
      renderCockpit();
    }
    flashTUI(lang === "tr" ? "✓ kısa prompt kopyalandı" : "✓ copied compact prompt", true);
  });
  btnPreview.addEventListener("click", () => {
    helpOpen = false;
    previewOpen = !previewOpen;
    focusedPane = "diagnosis";
    renderCockpit();
  });
  btnFollowUp.addEventListener("click", () => {
    helpOpen = false;
    followUpOpen = !followUpOpen;
    previewOpen = false;
    focusedPane = "diagnosis";
    renderCockpit();
    if (followUpOpen) diagBody.scrollTop = diagBody.scrollHeight;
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
      } else if (!userPaused && !prefersReduced() && !limitedData()) {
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
    baAfter.style.setProperty("--split", val + "%");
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
    return demoVideo && Number.isFinite(demoVideo.duration) && demoVideo.duration > 0 ? demoVideo.duration : 32;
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
        if (e.isIntersecting && !demoVideo.poster) demoVideo.poster = demoVideo.dataset.poster;
        if (e.intersectionRatio >= 0.35 && !prefersReduced() && !limitedData() &&
            !userPaused && demoPanelFlow.classList.contains("active")) {
          startWalkthrough();
        } else if (!e.isIntersecting && !demoVideo.paused) {
          stopWalkthrough();
        }
      });
    }, { threshold: [0, 0.35] });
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
  function updateProviderNote() {
    const provider = document.querySelector("[data-prov].active").dataset.prov;
    document.getElementById("provNote").textContent = I18N[lang]["provider." + provider];
  }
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
      updateProviderNote();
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
      btn.addEventListener("focus", () => renderKeyDetail(k));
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
  heroCockpit.addEventListener("keydown", (e) => {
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

    {
      const list = filteredIncidents();
      if (e.key === "Escape") {
        if (helpOpen) { helpOpen = false; renderCockpit(); return; }
        if (previewOpen) { previewOpen = false; renderCockpit(); return; }
        if (zoomed) { zoomed = false; syncPaneChrome(); return; }
        if (serviceFilter) { serviceFilter = ""; renderCockpit(); return; }
      }
      if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
        e.preventDefault();
        const order = ["incidents", "stream", "diagnosis"];
        const dir = e.key === "ArrowLeft" ? -1 : 1;
        setFocusPane(order[(order.indexOf(focusedPane) + dir + order.length) % order.length]);
        return;
      }
      if ((e.key === "j" || e.key === "ArrowDown") && list.length && focusedPane === "incidents") {
        e.preventDefault();
        const idx = list.findIndex((i) => i.id === selectedId);
        selectedId = list[(idx + 1) % list.length].id;
        previewOpen = false;
        renderCockpit();
        return;
      }
      if ((e.key === "k" || e.key === "ArrowUp") && list.length && focusedPane === "incidents") {
        e.preventDefault();
        const idx = list.findIndex((i) => i.id === selectedId);
        selectedId = list[(idx - 1 + list.length) % list.length].id;
        previewOpen = false;
        renderCockpit();
        return;
      }
      if (["j", "k", "ArrowUp", "ArrowDown"].includes(e.key)) {
        e.preventDefault();
        const pane = focusedPane === "stream" ? streamEl : diagBody.querySelector(".diag-pre") || diagBody;
        pane.scrollBy(0, ["j", "ArrowDown"].includes(e.key) ? 48 : -48);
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
      if (e.key === "z") {
        toggleZoom();
        return;
      }
      if (e.key === "H") {
        helpOpen = !helpOpen;
        previewOpen = false;
        focusedPane = "diagnosis";
        renderCockpit();
        return;
      }
      if (e.key === "s") {
        cycleServiceFilter();
        return;
      }
      if (["d", "U", "x"].includes(e.key)) {
        handleTUIAction(e.key);
        return;
      }
      if (e.key === "l") {
        copyVisibleLogs();
        return;
      }
      if (e.key === "a") {
        const cur = list.find((i) => i.id === selectedId);
        if (cur && cur.state !== "diagnosed") {
          analyzeIncident(cur);
          return;
        }
      }
      if (e.key === "=" || e.key === "0") {
        tuiWorkspace.style.removeProperty("--tui-left");
        tuiWorkspace.style.removeProperty("--tui-inc");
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
