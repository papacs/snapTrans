// Playwright CLI run-code entry point. Run against the local Vite demo only.
// Each case gets fresh browser storage and an in-memory clipboard.
async page => {
  const url = page.url();
  if (!/^http:\/\/(127\.0\.0\.1|localhost):\d+\/$/.test(url)) {
    throw new Error("Open the local snapTrans Vite root before running this check.");
  }
  const browser = page.context().browser();
  const results = [];

  async function run(dpi, translate) {
    const context = await browser.newContext({
      viewport: { width: 1289, height: 859 }, deviceScaleFactor: dpi
    });
    try {
      const p = await context.newPage();
      p.setDefaultTimeout(8000);
      await p.addInitScript(() => {
        localStorage.setItem("snaptrans.config", JSON.stringify({ theme: "light", uiLanguage: "zh-CN" }));
        Object.defineProperty(navigator, "clipboard", { value: {
          async write(items) {
            const bitmap = await createImageBitmap(await items[0].getType("image/png"));
            const canvas = document.createElement("canvas");
            canvas.width = bitmap.width;
            canvas.height = bitmap.height;
            const dest = canvas.getContext("2d");
            dest.drawImage(bitmap, 0, 0);
            bitmap.close();
            const { width, height, bytes } = window.expectedCrop;
            if (canvas.width !== width || canvas.height !== height) {
              window.exportReport = { error: "PNG dimensions changed" };
              return;
            }
            const actual = dest.getImageData(0, 0, width, height).data;
            let changed = 0, edge = 0;
            for (let i = 0; i < actual.length; i += 4) {
              if (bytes[i] === actual[i] && bytes[i + 1] === actual[i + 1] &&
                  bytes[i + 2] === actual[i + 2] && bytes[i + 3] === actual[i + 3]) continue;
              changed++;
              const x = i / 4 % width, y = Math.floor(i / 4 / width);
              if (x < 5 || y < 5 || x >= width - 5 || y >= height - 5) edge++;
            }
            window.exportReport = { changed, edge };
          }
        } });
      });
      await p.goto(url);
      if (await p.evaluate(() => Boolean(window.go?.desktop?.App))) throw new Error("Expected browser demo");
      await p.getByRole("button", { name: translate ? "Capture" : "截图与涂鸦", exact: true }).click();
      await p.getByTestId("capture-hint").waitFor();
      const expected = await p.locator("section.cursor-crosshair canvas").evaluate(canvas => {
        const x = Math.round(201 * canvas.width / 1289), y = Math.round(120 * canvas.height / 859);
        const width = Math.round(1120 * canvas.width / 1289) - x;
        const height = Math.round(754 * canvas.height / 859) - y;
        const bytes = canvas.getContext("2d").getImageData(x, y, width, height).data;
        window.expectedCrop = { width, height, bytes };
        return { width, height, left: 990 * x / canvas.width, top: 660 * y / canvas.height };
      });

      await p.mouse.move(1120, 754);
      await p.mouse.down();
      await p.mouse.move(201, 120, { steps: 4 });
      const badge = await p.getByTestId("selection-size").innerText();
      if (badge !== expected.width + " × " + expected.height) throw new Error("Wrong pixel size in badge");
      await p.mouse.up();
      const panel = translate ? "result-panel" : "screenshot-viewport";
      await p.getByTestId(translate ? "retranslate" : panel).waitFor();
      if (!translate) {
        const editor = p.getByTestId(panel);
        const bounds = await editor.boundingBox();
        if (JSON.stringify(bounds) !== JSON.stringify(await editor.locator("canvas").boundingBox())) {
          throw new Error("Annotation canvas does not fill the selection");
        }
      }
      await p.setViewportSize({ width: 990, height: 660 });
      await p.waitForFunction(({ panel, left, top }) => {
        const box = document.querySelector('[data-testid="' + panel + '"]').getBoundingClientRect();
        return Math.abs(box.x - left) < 0.1 && Math.abs(box.y - top) < 0.1;
      }, { panel, ...expected });
      if (translate) await p.getByRole("button", { name: "Copy translated screenshot", exact: true }).click();
      else await p.getByTestId("screenshot-complete").click();
      await p.waitForFunction(() => Boolean(window.exportReport));
      const report = await p.evaluate(() => window.exportReport);
      if (report.error || report.edge || (translate ? !report.changed : report.changed !== 0)) {
        throw new Error("Unexpected PNG at " + dpi + "x, translation=" + translate + " " + JSON.stringify(report));
      }
      results.push({ dpi, translate, badge, ...report });
    } finally {
      await context.close();
    }
  }
  for (const dpi of [1, 1.25, 1.5, 1.75, 2]) {
    await run(dpi, false);
    await run(dpi, true);
  }
  return results;
}
