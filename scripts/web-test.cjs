const { chromium } = require("playwright"),
  assert = require("node:assert"),
  { pathToFileURL } = require("node:url");
(async () => {
  const b = await chromium.launch({ channel: "chrome", headless: true });
  try {
    for (const [lang, width] of [
      ["tr", 1440],
      ["en", 390],
      ["en", 1280],
      ["tr", 375],
      ["en", 768],
      ["tr", 1024],
      ["tr", 320],
    ]) {
      const p = await b.newPage({
        viewport: { width, height: 850 },
        reducedMotion: width === 1280 ? "no-preference" : "reduce",
      });
      const errors = [];
      const media = [];
      p.on("request", (req) => {
        if (/\.(mp4|webm|webp|png)(\?|$)/.test(req.url())) media.push(req.url());
      });
      if (width === 320) {
        await p.addInitScript(() => Object.defineProperty(navigator, "connection", {
          value: { saveData: true },
        }));
      }
      p.on("pageerror", (e) => errors.push(String(e)));
      await p.route(/^https?:/, (r) => r.abort());
      await p.addInitScript(() =>
        Object.defineProperty(navigator, "clipboard", {
          value: {
            writeText: async (t) => {
              if (window.rejectCopy) throw Error();
              window.copied = t;
            },
          },
        }),
      );
      p.setDefaultTimeout(6000);
      await p.goto(pathToFileURL("web/index.html").href + "?lang=" + lang);
      const film = p.locator("#film");
      await film.scrollIntoViewIfNeeded();
      if (width === 1280) await p.waitForFunction(() => film.currentTime > 0);
      assert(!media.some((url) => /film-|demo[.-]/.test(url)), media.join(", "));
      assert.equal(media.some((url) => url.endsWith("teaser.mp4")), width === 1280);
      assert(await p.locator("#heroCockpit").isHidden());
      await p.locator(width === 1440 ? "#watchFilm" : "#filmPlay").click();
      await p.waitForFunction(() => film.controls && !film.muted && film.currentTime > 0);
      const source = width === 320 ? "lite.webm" : width <= 800 ? "720.mp4" : "1080.mp4";
      assert((await film.getAttribute("src")).endsWith(source));
      if (width === 1280) {
        await p.locator("#keys").evaluate((node) => node.scrollIntoView({ behavior: "instant" }));
        await p.waitForFunction(() => film.paused);
        await film.scrollIntoViewIfNeeded();
        await film.evaluate((v) => v.play());
      }
      await p.locator("#showTerminal").click();
      assert(await film.evaluate((v) => v.paused));
      await p.locator("#showFilm").click();
      await film.evaluate(async (v) => {
        v.currentTime = v.duration - 0.2;
        await v.play();
      });
      await p.locator("#filmEnd").waitFor();
      if (width === 1280) {
        await p.locator("#filmReplay").click();
        await p.waitForFunction(() => !film.paused && film.currentTime < 2);
        await p.locator("#showTerminal").click();
      } else {
        await p.locator("#filmTry").click();
        assert(await p.locator("#heroCockpit").isVisible());
      }
      const group = p.getByRole("group", { name: "Vigil demo" });
      await group.focus();
      await p.keyboard.press("ArrowRight");
      await p.keyboard.press("Tab");
      assert(!(await group.evaluate((e) => document.activeElement === e)));
      await p.keyboard.press("Shift+Tab");
      assert(await group.evaluate((e) => document.activeElement === e));
      await p.keyboard.press("Shift+Tab");
      assert(!(await group.evaluate((e) => document.activeElement === e)));
      const press = (k) => p.keyboard.press(k),
        el = (x) => p.locator(x);
      console.log(
        lang,
        width,
        errors,
        await p.evaluate(() => [
          document.documentElement.lang,
          document.documentElement.scrollWidth,
          heroCockpit.offsetHeight,
        ]),
      );
      await group.focus();
      await press("p");
      await press("j");
      assert(await el(".diag-pre").evaluate((n) => n.scrollTop > 0), "scroll");
      await press("y");
      await p.waitForFunction(() =>
        window.copied?.includes("no-promo fallback"),
      );
      assert(!(await el(".diag-pre").count()));
      await press("d");
      assert.equal(await el("#hdrTokCount").textContent(), "685 tok");
      await press("U");
      assert(await el("[data-inc=api].active").count());
      await el("[data-inc=postgres]").click();
      await press("x");
      assert(!(await el("#btnPreview").isVisible()));
      await press("a");
      assert.equal(await el("#hdrTokCount").textContent(), "1095 tok");
      if (width > 1000) {
        await el("#tuiFilter").fill("missing");
        assert(!(await el("#btnPreview").isVisible()));
        assert(!(await el(".diag-root-strong").count()));
        await el("#tuiFilter").fill("");
      }
      await group.focus();
      await p.evaluate(() => (window.rejectCopy = true));
      await press("y");
      await el("#tuiFlash.is-err").waitFor({ state: "attached" });
      await el("#playerToggle").click();
      await p.waitForFunction(() => demoVideo.duration === 32);
      for (let t of [0, 3, 7, 11, 15, 21]) {
        await el('[data-jump="' + t + '"]').evaluate((n) => n.click());
        await p.waitForFunction(
          (t) =>
            demoVideo.currentTime >= t &&
            demoVideo.currentTime < t + 1 &&
            !demoVideo.seeking &&
            document.querySelector("[data-jump].active").dataset.jump == t,
          t,
        );
      }
      await el("[data-demo-tab=compare]").click();
      assert(await el("#demoPanelCompare").isVisible());
      if (width <= 640) {
        for (const view of ["before", "after"]) {
          await el("[data-ba-view=" + view + "]").click();
          assert(await el(".ba-" + view).isVisible());
          assert.equal(
            await el(".ba-" + view).evaluate(
              (n) => getComputedStyle(n).clipPath,
            ),
            "none",
          );
        }
      } else {
        await el("#baRange").fill("20");
        assert(
          (
            await el("#baAfter").evaluate((n) => getComputedStyle(n).clipPath)
          ).includes("20%"),
        );
      }
      for (let prov of ["ollama", "openai", "openrouter", "gemini"]) {
        await el("[data-prov=" + prov + "]").click();
        assert(await el("#provSnippet").textContent());
      }
      await el("#keys").scrollIntoViewIfNeeded();
      assert.equal(
        await p.evaluate(() => document.documentElement.scrollWidth),
        width,
      );
      assert.equal(await el("#qsCode2").textContent(), "vigil init");
      assert.equal(await el(".btn-primary").getAttribute("href"), "#keys");
      assert.equal(
        await el(".brand-ver").textContent(),
        require("fs")
          .readFileSync("cmd/vigil/main.go", "utf8")
          .match(/const version = "(.*?)"/)[1],
      );
      await el("[data-lang=" + (lang === "en" ? "tr" : "en") + "]").click();
      assert.notEqual(await p.locator("html").getAttribute("lang"), lang);
      assert(await el("#privacy p").first().textContent());
      assert(await el("#provNote").textContent());
      console.log(
        "passed",
        lang,
        width,
        await el("#playerPhase").textContent(),
        errors,
      );
      assert(!errors.length);
      await p.close();
    }
  } finally {
    await b.close();
    console.log("closed", !b.isConnected());
  }
})().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
