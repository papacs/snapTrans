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
          async write(items) {
            const img = await createImageBitmap(await items[0].getType("image/png"));
            const canvas = document.createElement("canvas");
            canvas.width = img.width;
            canvas.height = img.height;
            const ctx = canvas.getContext("2d");
            ctx.drawImage(img, 0, 0);
            img.close();
            const d = devicePixelRatio;
            const pixels = (x,y,w,h) => ctx.getImageData(x*d,y*d,w*d,h*d).data;
            const preserved = pixels(428,160,100,120).every((v,i) => v === window.reference[i]);
            const extended = pixels(64,240,32,20).some(v => v < 128);
            const corner = pixels(388,336,32,32).every((v,i) => v === window.corner[i]);
            const wrapped = pixels(264,312,100,36).some(v => v < 128);
            window.exportCheck = { preserved, extended, corner, wrapped };
          }
        } });
        localStorage.setItem("snaptrans.config", JSON.stringify({ uiLanguage: "zh-CN", autoCopy: false }));
      });
      await p.goto(url);
      await p.getByRole("button", { name: "Capture", exact: true }).waitFor();
      await p.evaluate(() => {
        if (window.go?.desktop?.App) throw Error("Unexpected native bridge");
        const src = document.createElement("canvas");
        const scale = devicePixelRatio;
        src.width = 960 * scale;
        src.height = 640 * scale;
        const ctx = src.getContext("2d");
        ctx.scale(scale, scale);
        ctx.fillStyle = "#fff";
        ctx.fillRect(0, 0, 960, 640);
        ctx.translate(180, 120);
        ctx.font = "15px Segoe UI";
        ctx.fillStyle = "#b8bbc1";
        ctx.fillText("Review your invoice before paying.", 20, 36);
        ctx.fillStyle = "#334155";
        ctx.fillText("Check the billing address before paying.", 20, 126);
        ctx.fillStyle = "#0e7490";
        ctx.fillRect(20, 136, 540, 3);
        ctx.fillRect(354, 112, 3, 16);
        ctx.fillRect(402, 244, 12, 12);
        ctx.fillStyle = "#243548";
        ctx.fillText("Send the shipment by courier", 20, 186);
        ctx.fillText("125.50", 430, 186);
        ctx.fillText("Collect it at the front desk", 20, 210);
        ctx.fillText("15.00", 430, 210);
        ctx.fillText("Tax", 20, 256);
        ctx.fillText("Paid", 324, 256);
        ctx.fillText("18.60", 430, 256);
        ctx.fillText("Review your delivery options.", 20, 306);
        ctx.fillStyle = "#0e7490";
        ctx.fillRect(392,344,16,16);
        ctx.fillRect(20,372,540,2);
        window.corner = ctx.getImageData(568*scale,456*scale,32*scale,32*scale).data;
        window.reference = ctx.getImageData(608 * scale, 280 * scale, 100 * scale, 120 * scale).data;
        return window.emitSample("capture-start", { width:src.width, height:src.height, source:"browser", mode:"translate", image:src.toDataURL() });
      });
      await p.getByTestId("capture-hint").waitFor();
      await p.mouse.move(180, 120);
      await p.mouse.down();
      await p.mouse.move(780, 520);
      await p.mouse.up();
      await p.evaluate(() => {
        const block = (text, x, y, w, h=20) => ({text, x:x/600, y:y/400, width:w/600, height:h/400});
        const blocks = [
          block("Review your invoice before paying.",20,20,260),
          block("Check the billing address before paying.",20,110,290),
          // OCR padding overlaps the next row by 6px and the amount by 8px.
          block("Send the shipment by courier",20,166,416,30), block("125.50",428,170,76),
          block("Collect it at the front desk",20,190,416,30), block("15.00",428,194,76),
          block("Tax",20,240,30), block("Paid",324,240,34), block("18.60",430,240,76),
          block("Review your delivery options.",20,290,220),
        ];
        window.emitSample("ocr-result", { blocks, text:blocks.map(b=>b.text).join("\n") });
        window.emitSample("translation-start", {});
        window.emitSample("translation-token", { token:
          "[1] 请在付款前仔细核对发票上的订单编号和商品金额。\n[2] 请在付款前核对账单地址，确认街道、城市、邮政编码和收件人信息均无误。\n[3] 通过快递配送" });
      });
      await p.waitForFunction(() => document.body.textContent.includes("通过快递配送"));
      const partial = await p.evaluate(() => {
        const rows = [...document.querySelectorAll('[data-testid="translation-line"],[data-testid="ocr-block"]')];
        return rows.find(el => el.textContent.includes("通过快递配送"))?.getBoundingClientRect().toJSON();
      });
      if (!partial || partial.bottom > 313 || partial.right > 608) throw Error("Partial overlap " + JSON.stringify(partial));
      await p.evaluate(() => {
        window.emitSample("translation-token", { token:
          "\n[5] 在服务台领取\n[7] 应缴税款合计\n[8] 已完成支付" });
        window.emitSample("translation-token", { token:
          "\n[10] 请仔细查看可用的配送方式，选择合适的送达时间，并确认收货地址和联系电话准确无误。如有特殊要求，请在提交订单前添加配送备注。" });
        window.emitSample("translation-done", {});
      });
      await p.getByRole("button", {name:"Show full translation"}).waitFor();
      const stats = await p.evaluate(partial => {
        const rows = [...document.querySelectorAll('[data-testid="translation-line"],[data-testid="ocr-block"]')];
        const boxes = rows.map(el => el.getBoundingClientRect());
        if (rows.length !== 7 || rows[0].children.length !== 2 || rows[0].title ||
            rows[6].title || rows[6].children.length < 3 || !rows[6].textContent.endsWith("配送备注。") ||
            boxes[6].right >= 572 || boxes[6].width <= 220 || boxes[6].bottom >= 492 ||
            boxes[0].height <= 20 || !rows[1].title || boxes[1].bottom > 256 ||
            boxes[1].right >= 534 || rows[4].title || boxes[4].width < 80 || boxes[4].left !== 200 ||
            rows[5].title || boxes[5].right >= 582 ||
            boxes[2].bottom !== partial.bottom || boxes[2].bottom > boxes[3].top || boxes[2].right > 608 || boxes[3].right > 608 ||
            rows.some(el => el.scrollHeight > el.clientHeight || el.scrollWidth > el.clientWidth)) {
          throw Error("Unexpected text or overlap " + JSON.stringify(boxes));
        }
        const color = getComputedStyle(rows[0]).color;
        if (color !== "rgb(15, 23, 42)") throw Error("Faint ink not replaced " + color);
        return { rows: rows.length, wrappedHeight: boxes[0].height, ruleClearance: 256 - boxes[1].bottom, labelWidth: boxes[4].width, color, paragraphWidth: boxes[6].width, lines: rows[6].children.length };
      }, partial);
      if (dpi === 1.5) await p.screenshot({ path: "output/playwright/quality17/overlay.png", clip: { x: 180, y: 120, width: 600, height: 400 } });
      await p.getByRole("button", {name:"Show full translation"}).click();
      if (!(await p.getByTestId("full-translation").innerText()).includes("收件人信息均无误")) throw Error("Missing text");
      await p.keyboard.press("Escape");
      await p.getByTestId("full-translation").waitFor({ state: "hidden" });
      await p.getByRole("button", {name:"Copy translated screenshot"}).click();
      await p.waitForFunction(() => !!window.exportCheck);
      const exported = await p.evaluate(() => window.exportCheck);
      if (!exported.preserved || !exported.extended || !exported.corner || !exported.wrapped) throw Error("Bad export at " + dpi + "x " + JSON.stringify(exported));
      results.push({ dpi, ...stats, ...exported });
    } finally {
      await context.close();
    }
  }
  return results;
}
