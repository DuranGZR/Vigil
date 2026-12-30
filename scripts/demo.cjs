const { createCanvas } = require("@napi-rs/canvas"),
  fs = require("fs");
const path = require("node:path"),
  { execFileSync } = require("node:child_process");
const root = path.resolve(__dirname, "..");
process.chdir(root);
const version = fs
  .readFileSync("cmd/vigil/main.go", "utf8")
  .match(/const version = "(v[\d.]+)"/)[1];
const dir = fs.mkdtempSync(
  path.join(require("node:os").tmpdir(), "vigil-demo-"),
);
async function main() {
  try {
    execFileSync(
      "go",
      ["test", "-count=1", "./internal/tui", "-run", "^TestCaptureDemo$"],
      { stdio: "inherit", env: { ...process.env, VIGIL_MEDIA_DIR: dir } },
    );
    process.chdir(dir);
    let s = JSON.parse(fs.readFileSync("shots.json", "utf8")),
      cmd = "vigil --src .";
    for (let n = cmd.length; n >= 0; n--)
      s.unshift({
        At: n ? 12 + n * 4 : 0,
        Label: "Launch vigil",
        cmd: cmd.slice(0, n),
      });
    let list = "",
      c = createCanvas(1920, 1080),
      g = c.getContext("2d");
    function rect(x, y, w, h, r, col) {
      g.fillStyle = col;
      g.beginPath();
      g.roundRect(x, y, w, h, r);
      g.fill();
    }
    function print(t, x, y, col, size = 26, b = false) {
      g.fillStyle = col;
      g.font = (b ? "bold " : "") + size + 'px Consolas, "Segoe UI Symbol"';
      g.fillText(t, x, y);
    }
    for (let [i, o] of s.entries()) {
      rect(0, 0, 1920, 1080, 0, "#09090b");
      rect(22, 10, 1876, 1060, 22, "#303038");
      rect(24, 12, 1872, 1056, 20, "#0f0f12");
      rect(25, 13, 1870, 56, 20, "#1c1c22");
      rect(25, 48, 1870, 21, 0, "#1c1c22");
      ["#ff6259", "#ffbe40", "#32ce55"].forEach((t, j) =>
        rect(56 + j * 32, 32, 18, 18, 9, t),
      );
      print("vigil " + version + "   /   shop-api", 176, 50, "#b2b2bf");
      print(o.Label, 1860 - o.Label.length * 15, 50, "#54dfad", 27, true);
      if (!o.View) {
        print("›", 65, 146, "#54dfad", 44, true);
        print(o.cmd, 110, 146, "#fff", 42);
        rect(110 + 23 * o.cmd.length, 110, 20, 44, 1, "#54dfad");
      } else
        o.View.split("\n").forEach((line, k) => {
          let x = 60,
            y = 87 + k * 30,
            fg = "#ddd",
            bg = "",
            bold = false;
          for (let t of line.split(/(\x1b\[[0-9;]*m)/g)) {
            if (t.startsWith("\x1b")) {
              let a = t.slice(2, -1).split(";").map(Number);
              while (a.length) {
                let p = a.shift();
                if (!p) {
                  fg = "#ddd";
                  bg = "";
                  bold = false;
                } else if (p === 1) bold = true;
                else if (p === 38 || p === 48) {
                  a.shift();
                  let rgb = a.splice(0, 3);
                  if (p === 38)
                    fg =
                      rgb[0] === rgb[1] && rgb[0] < 125
                        ? "#90909c"
                        : "rgb(" + rgb + ")";
                  else bg = "rgb(" + rgb + ")";
                }
              }
              continue;
            }
            for (let ch of t) {
              if (bg) rect(x, y, 15, 30, 0, bg);
              const dirs = {
                "│": "ud",
                "─": "lr",
                "╭": "rd",
                "╮": "ld",
                "╰": "ru",
                "╯": "lu",
              }[ch];
              if (dirs) {
                g.strokeStyle = fg;
                g.lineWidth = 2;
                g.beginPath();
                for (let d of dirs) {
                  g.moveTo(x + 8, y + 15);
                  g.lineTo(
                    x + ({ l: 0, r: 15 }[d] ?? 8),
                    y + ({ u: 0, d: 30 }[d] ?? 15),
                  );
                }
                g.stroke();
              } else if (ch !== " ") print(ch, x, y + 23, fg, 26, bold);
              x += 15;
            }
          }
        });
      fs.writeFileSync("f" + o.At + ".png", c.toBuffer("image/png"));
      if (o.At < 960)
        list +=
          "file f" +
          o.At +
          ".png\noption framerate 30\nduration " +
          (((s[i + 1]?.At ?? 960) - o.At) / 30).toFixed(8) +
          "\n";
    }
    fs.writeFileSync("list.txt", list + "file f858.png\noption framerate 30\n");
    function encode(args, output) {
      execFileSync(
        "ffmpeg",
        ["-y", "-loglevel", "error", ...args, path.join(root, output)],
        { stdio: "inherit" },
      );
    }
    const input = ["-f", "concat", "-safe", "0", "-i", "list.txt"];
    encode(
      [
        ...input,
        "-vf",
        "fps=30,format=yuv420p",
        "-frames:v",
        "960",
        "-c:v",
        "libx264",
        "-preset",
        "slow",
        "-crf",
        "17",
        "-movflags",
        "+faststart",
      ],
      "web/assets/demo.mp4",
    );
    encode(
      [
        ...input,
        "-filter_complex",
        "fps=10,scale=1024:576:flags=lanczos,split[a][b];[a]palettegen=max_colors=128[p];[b][p]paletteuse=dither=none:diff_mode=rectangle",
        "-t",
        "32",
        "-loop",
        "0",
      ],
      "docs/assets/demo.gif",
    );
    for (const [frame, out] of [
      [90, "docs/assets/picker"],
      [630, "docs/assets/prompt-preview"],
      [960, "docs/assets/followup"],
      [450, "web/assets/demo-poster"],
    ]) {
      encode(
        [
          "-i",
          "f" + frame + ".png",
          "-vf",
          "format=rgb24",
          "-compression_level",
          "9",
        ],
        out + ".png",
      );
    }
    const card = createCanvas(1200, 630),
      ctx = card.getContext("2d");
    ctx.fillStyle = "#0b0b0e";
    ctx.fillRect(0, 0, 1200, 630);
    function title(t, x, y, font, color = "#fafafa") {
      ctx.font = font;
      ctx.fillStyle = color;
      ctx.fillText(t, x, y);
    }
    ctx.save();
    ctx.translate(74, 76);
    ctx.rotate(Math.PI / 4);
    ctx.strokeStyle = "#34d399";
    ctx.lineWidth = 3;
    ctx.strokeRect(-12, -12, 24, 24);
    ctx.restore();
    title("vigil", 116, 90, "bold 40px Consolas");
    title(version, 241, 88, "26px Consolas", "#34d399");
    title("Stop reading", 54, 230, "68px Georgia");
    title("Docker logs.", 54, 308, "68px Georgia");
    title("See the root cause.", 54, 390, "italic 58px Georgia");
    title("0 tokens while watching", 54, 506, "25px Consolas", "#34d399");
    title(
      "Read-only AI tools  /  [y] Copy fix prompt",
      54,
      566,
      "22px Consolas",
      "#a1a1aa",
    );
    const diagnostic = await require("@napi-rs/canvas").loadImage("f450.png");
    ctx.drawImage(diagnostic, 734, 116, 1130, 665, 562, 118, 616, 363);
    fs.writeFileSync(
      path.join(root, "web/og-card.png"),
      card.toBuffer("image/png"),
    );
  } finally {
    process.chdir(root);
    fs.rmSync(dir, { recursive: true, force: true });
  }
}
main().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
