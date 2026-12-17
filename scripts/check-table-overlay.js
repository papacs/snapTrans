// Playwright CLI run-code. Supply synthetic events only in a fresh Vite page.
async page => {
  const url = page.url();
  if (!/^http:\/\/(127\.0\.0\.1|localhost):\d+\/$/.test(url)) throw new Error("Open the local Vite demo");
  const results = [];
  for (const dpi of [1, 1.25, 1.5, 1.75, 2]) {
    const context = await page.context().browser().newContext({
      viewport: { width: 960, height: 640 }, deviceScaleFactor: dpi,
    });
    try {
      const p = await context.newPage();
      p.setDefaultTimeout(6000);
      await p.addInitScript(() => {
        const events = new Map();
        window.runtime = { EventsOn(name, callback) {
          events.set(name, callback);
          return () => events.delete(name);
        } };
        window.emitSample = (name, payload) => events.get(name)({ generation: 1, ...payload });
        Object.defineProperty(navigator, "clipboard", { value: {
          async writeText(text) { window.copiedText = text; },
          async write(items) {
            const bitmap = await createImageBitmap(await items[0].getType("image/png"));
            const canvas = document.createElement("canvas");
            canvas.width = bitmap.width;
            canvas.height = bitmap.height;
            const ctx = canvas.getContext("2d");
            ctx.drawImage(bitmap, 0, 0);
            bitmap.close();
            const d = devicePixelRatio;
            const read = (x,y,w,h) => ctx.getImageData(x*d,y*d,w*d,h*d).data;
            const changed = window.samples.filter(({ rect, before }) =>
              read(...rect).some((v, i) => v !== before[i]));
            window.checked = { changed: changed.map(s => s.rect), count: window.samples.length };
          }
        } });
        localStorage.setItem("snaptrans.config", JSON.stringify({ uiLanguage: "zh-CN", autoCopy: true }));
      });
      await p.goto(url);
      await p.getByRole("button", { name: "Capture", exact: true }).waitFor();
      await p.evaluate(() => {
        if (window.go?.desktop?.App) throw Error("Unexpected native bridge");
        const src = document.createElement("canvas"), d = devicePixelRatio;
        src.width = 960*d;
        src.height = 640*d;
        const ctx = src.getContext("2d");
        ctx.scale(d, d);
        ctx.translate(180, 120);
        ctx.fillStyle = "#111827";
        ctx.fillRect(-180,-120,960,640);
        const blocks = window.blocks = [], checks = [];
        function label(text, x, y, w, h, pad = 10) {
          blocks.push({ text, x:x/600, y:y/400, width:w/600, height:h/400 });
          ctx.fillStyle = "#d7e1ef";
          ctx.fillText(text, x + pad, y + h/2 + 5);
        }
        ctx.font = "16px Segoe UI";
        ctx.fillStyle = "#22c9a3";
        ctx.fillRect(24,24,16,16);
        label("Billing activity", 20, 20, 190, 24, 28);
        checks.push([20,20,20,24]);
        ctx.font = "14px Segoe UI";
        const rows = [
          ["Activity", "Reference", "Amount"],
          ["Service charge", "AC-00628", "USD 146.90"],
          ["Due 2026-12-17", "AC-00629", "USD 112.50"],
          ["Invoice AC-00630", "AC-00630", "USD 80.40"],
          ["Refund 83.75", "AC-00631", "USD 83.75"],
          ["Tax 12.50", "AC-00632", "USD 12.50"],
          ["Account credit", "AC-00633", "USD 32.70"]
        ];
        const x = [20,284,448,580];
        rows.forEach((row,i) => {
          const y = 64+i*28;
          ctx.fillStyle = i === 0 ? "#303d54" : i%2 ? "#182334" : "#1e293b";
          ctx.fillRect(20,y,560,28);
          row.forEach((v,j) => label(v, x[j], y, x[j+1] - x[j] + 1, 29));
        });
        ctx.fillStyle = "#53627a";
        for (let y=64; y<=260; y+=28) {
          ctx.fillRect(20,y,561,1);
          checks.push([20,y,561,2]);
        }
        for (const v of x) {
          ctx.fillRect(v,64,1,197);
          checks.push([v,64,2,197]);
        }
        checks.push([284,92,296,168], [20,120,264,84]);
        label("Updated 16:40", 20, 276, 180, 24);
        // One two-line description spans both currency rows.
        ctx.fillStyle = "#1e293b";
        ctx.fillRect(20,320,560,56);
        blocks.push({text:"Card payments and international charges", x:20/600,y:320/400,width:265/600,height:57/400});
        ctx.fillStyle = "#d7e1ef";
        ctx.fillText("Card payments and", 30, 340);
        ctx.fillText("international charges", 30, 362);
        label("AC-00641",284,320,165,29);
        label("€38.50",448,320,133,29);
        label("AC-00642",284,348,165,29);
        label("£46.25",448,348,133,29);
        ctx.fillStyle = "#53627a";
        for (const v of x) ctx.fillRect(v,320,1,57);
        ctx.fillRect(20,320,561,1);
        ctx.fillRect(284,348,297,1);
        ctx.fillRect(20,376,561,1);
        checks.push([20,320,561,1],[20,376,561,1],[20,320,1,57],[284,320,297,57]);
        window.samples = checks.map(rect => ({
          rect, before: ctx.getImageData((180+rect[0])*d,(120+rect[1])*d,rect[2]*d,rect[3]*d).data,
        }));
        return window.emitSample("capture-start", {width:src.width,height:src.height,source:"browser",mode:"translate",image:src.toDataURL()});
      });
      await p.getByTestId("capture-hint").waitFor();
      await p.mouse.move(180, 120);
      await p.mouse.down();
      await p.mouse.move(780, 520);
      await p.mouse.up();
      await p.evaluate(() => {
        const blocks = window.blocks;
        window.emitSample("ocr-result", { blocks, text:blocks.map(b=>b.text).join("\n") });
        window.emitSample("translation-start", {});
        window.emitSample("translation-token", {token:
          "[1] 账单明细\n[2] 项目\n[3] 参考编号\n[4] 金额\n[5] 服务费\n[8] 到期日 2026-12-18\n[11] 发票 AC-00639\n[14] 退款 83.79\n[17] 税款 12."});
      });
      await p.getByText("服务费", {exact:true}).waitFor();
      const selector = '[data-testid="translation-line"],[data-testid="ocr-block"]';
      if (await p.locator(selector).count() !== 5) throw Error("Premature overlay");
      await p.evaluate(() => {
        window.emitSample("translation-token", {token:"50\n[20] 账户余额\n[23] 更新时间 16:40\n[24] 银行卡支付和跨境交易产生的费用将在下个账期结算"});
        window.emitSample("translation-done", {});
      });
      await p.getByTestId("retained-fields").waitFor();
      await p.waitForFunction(() => !!window.copiedText);
      const stats = await p.evaluate(selector => {
        const rows = [...document.querySelectorAll(selector)];
        const boxes = rows.map(el => el.getBoundingClientRect());
        const expected = ["账单明细","项目","参考编号","金额","服务费","Due 2026-12-17","Invoice AC-00630","Refund 83.75","税款 12.50","账户余额","更新时间 16:40","银行卡支付和跨境交易产生的费用将在下个账期结算"];
        if (window.copiedText !== expected.join("\n")) throw Error("Mismatch in auto-copy " + window.copiedText);
        if (rows.length !== 9 || boxes[0].left < 220 || boxes[1].left <= 200 || boxes[1].right > 464 ||
            boxes[1].top <= 184 || boxes[1].bottom > 212 || rows.some(el=>el.scrollWidth>el.clientWidth || el.scrollHeight>el.clientHeight)) {
          throw Error("Grid bounds " + JSON.stringify(boxes));
        }
        const cells = rows.slice(1, -2).map(row => getComputedStyle(row));
        const merged = rows.at(-1), box = boxes.at(-1);
        if (merged.title || merged.children.length !== 2 || box.left <= 200 || box.right > 464 ||
            box.top <= 440 || box.bottom > 496 || getComputedStyle(merged).fontSize !== cells[0].fontSize)
          throw Error("Merged cell " + JSON.stringify({box, text:merged.innerText, font:getComputedStyle(merged).fontSize, expected:cells[0].fontSize}));
        if (cells.some(cell => cell.textAlign !== "left" || cell.fontSize !== cells[0].fontSize ||
            cell.color !== "rgb(215, 225, 239)")) throw Error("Inconsistent table styles " + cells.map(cell=>cell.fontSize));
        return {rows: rows.length, copied: expected.length, color: cells[0].color, size: cells[0].fontSize};
      },selector);
      if (!(await p.getByTestId("retained-fields").innerText()).includes("3")) throw Error("No warning");
      if (dpi === 1.5) await p.screenshot({ path:"output/playwright/quality18/table.png",clip:{x:180,y:120,width:600,height:400} });
      await p.getByRole("button",{name:"Show full translation"}).click();
      const full = await p.getByTestId("full-translation").innerText();
      if (!full.includes("Refund 83.75") || full.includes("83.79")) throw Error("Bad detail panel");
      await p.keyboard.press("Escape");
      await p.getByTestId("full-translation").waitFor({ state: "hidden" });
      await p.getByRole("button", {name:"Copy translated screenshot"}).click();
      await p.waitForFunction(() => !!window.checked);
      const check = await p.evaluate(() => window.checked);
      if (check.changed.length) throw Error("DPI " + dpi + " overwritten pixels " + JSON.stringify(check));
      results.push({ dpi, ...stats, ...check });
    } finally {
      await context.close();
    }
  }
  return results;
}
