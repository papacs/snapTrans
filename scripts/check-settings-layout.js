// Playwright CLI run-code entry point for the local Vite demo.
async page => {
  const url = page.url();
  if (!/^http:\/\/(127\.0\.0\.1|localhost):\d+\/$/.test(url)) {
    throw new Error("Open the local snapTrans Vite root before running this check.");
  }
  const browser = page.context().browser();
  const results = [];
  for (const uiLanguage of ["zh-CN", "en"]) {
    const context = await browser.newContext();
    try {
      const p = await context.newPage();
      p.setDefaultTimeout(8000);
      await p.addInitScript(language => {
        localStorage.setItem("snaptrans.config", JSON.stringify({ theme: "light", uiLanguage: language }));
      }, uiLanguage);
      await p.goto(url);
      await p.getByRole("button", { name: "Settings", exact: true }).click();
      const shell = p.getByTestId("settings-shell");
      await shell.waitFor();
      for (const [width, height] of [[680, 780], [680, 450], [480, 370], [380, 570], [640, 330]]) {
        await p.setViewportSize({ width, height });
        let minHeight = height;
        for (const tab of ["ai", "capture", "translation", "productivity", "experiments", "library"]) {
          await p.getByTestId("settings-tab-" + tab).click();
          const layout = await shell.evaluate(root => {
            const scroll = root.querySelector('[data-testid="settings-scroll"]');
            const save = root.querySelector('[type="submit"]').getBoundingClientRect();
            const clipped = [...root.querySelectorAll("button,input,textarea,select")].some(el => {
              const r = el.getBoundingClientRect();
              return r.width && r.height && (r.left < -1 || r.right > innerWidth + 1);
            });
            return {
              body: scroll.clientHeight,
              overflow: scroll.scrollWidth - scroll.clientWidth,
              clipped,
              saveVisible: save.height > 0 && save.top >= 0 && save.bottom <= innerHeight
            };
          });
          if (layout.body < 150 || layout.overflow > 1 || layout.clipped || !layout.saveVisible) {
            throw new Error(JSON.stringify({ uiLanguage, width, height, tab, ...layout }));
          }
          minHeight = Math.min(minHeight, layout.body);
        }
        results.push({ uiLanguage, width, height, minHeight });
      }
    } finally {
      await context.close();
    }
  }
  return results;
}
