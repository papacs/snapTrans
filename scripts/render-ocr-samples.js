// Playwright CLI run-code. Render only invented text in an isolated blank page.
async page => {
  const context = await page.context().browser().newContext({
    viewport: { width: 420, height: 142 }, deviceScaleFactor: 1
  });
  const samples = [
    ["small", 10], ["tiny", 9], ["dark", 10], ["faint", 11],
    ["pattern", 11], ["grid", 10], ["normal", 17], ["blank", 10],
    ["compact", 8], ["muted", 12], ["stripe", 10], ["grid-light", 11],
    ["micro", 7], ["dense", 9], ["washed", 11], ["texture", 10]
  ];
  try {
    const p = await context.newPage();
    for (const sample of samples) {
      await p.evaluate(([name, size]) => {
        document.body.style.margin = "0";
        const canvas = document.createElement("canvas");
        canvas.width = 420;
        canvas.height = 142;
        document.body.replaceChildren(canvas);
        const ctx = canvas.getContext("2d");
        ctx.fillStyle = name === "dark" ? "#18212f" : "#fbfcfe";
        ctx.fillRect(0, 0, 420, 142);
        if (name === "pattern" || name === "stripe" || name === "texture") {
          for (let x = 0; x < 420; x++) {
            const v = Math.round(184 + 24 * Math.sin(x / 20) + 9 * Math.sin(x / 2));
            ctx.fillStyle = "rgb(" + v + "," + (v + 9) + "," + (v + 22) + ")";
            ctx.fillRect(x, 0, 1, 142);
          }
        }
        ctx.font = size + 'px "Microsoft YaHei UI", sans-serif';
        if (name.startsWith("grid") || name === "dense") {
          ctx.fillStyle = name === "grid-light" ? "#dde4eb" : "#bbc6d0";
          for (const x of [8, 148, 282, 411]) ctx.fillRect(x, 10, 1, 120);
          for (let y = 10; y <= 130; y += 20) ctx.fillRect(8, y, 404, 1);
          ctx.fillStyle = "#192332";
          [
            ["Product", "Status", "Total"], ["Monitor", "Pending", "123.50"],
            ["Keyboard", "Shipped", "48.00"], ["Camera", "Ready", "72.90"],
            ["Adapter", "Paid", "15.80"], ["Printer", "Delivered", "259.00"]
          ].forEach((row, i) => row.forEach((text, j) => ctx.fillText(text, [20, 160, 294][j], 24 + i * 20)));
        } else if (name !== "blank") {
          ctx.fillStyle = name === "dark" ? "#e4eaf1" : name === "faint" ? "#c0c4ca" :
            name === "muted" ? "#e5e6ea" : name === "stripe" ? "#6a7380" :
            name === "washed" ? "#f1f2f4" : name === "texture" ? "#949da8" : "#172135";
          ["Order number 827194", "发票金额 123.50 元", "Delivery date 2026-12-17",
            "付款方式 信用卡", "Customer service center"].forEach((line, i) => ctx.fillText(line, 18, 23 + i * 26));
        }
      }, sample);
      await p.screenshot({ path: "output/playwright/quality11/" + sample[0] + ".png" });
    }
    // Second set varies the fonts, grid spacing, background and wording.
    const extra = ["price-list", "pale-text", "pale-dark", "wallpaper", "schedule"];
    await p.setViewportSize({width: 472, height: 164});
    for (const name of extra) {
      await p.evaluate(name => {
        const canvas = document.createElement("canvas");
        canvas.width = 472;
        canvas.height = 164;
        document.body.replaceChildren(canvas);
        const ctx = canvas.getContext("2d");
        ctx.fillStyle = name === "pale-dark" ? "#171a20" : "#fafafa";
        ctx.fillRect(0, 0, 472, 164);
        if (name === "wallpaper") {
          for (let x = 0; x < 472; x++) {
            const v = Math.round(190 + 26 * Math.sin(x / 36) + 7 * Math.cos(x / 2.6));
            ctx.fillStyle = "rgb(" + v + "," + v + "," + v + ")";
            ctx.fillRect(x, 0, 1, 164);
          }
        }
        if (name === "price-list") {
          ctx.fillStyle = "#a9b7c1";
          for (let i = 0; i <= 5; i++) ctx.fillRect(12, 12 + i * 27, 447, 1);
          for (const x of [12, 172, 344, 459]) ctx.fillRect(x, 12, 1, 136);
          ctx.fillStyle = "#233047";
          ctx.font = "10px Arial";
          [
            ["Item", "Quantity", "Cost"], ["Cable", "12", "59.95"], ["Mouse", "21", "10.00"],
            ["Dock", "15", "129.80"], ["Screen", "34", "699.00"]
          ].forEach((row, i) => row.forEach((label, j) => ctx.fillText(label, [23, 194, 370][j], 29 + i * 27)));
        } else {
          ctx.font = '11px "Microsoft YaHei"';
          ctx.fillStyle = name === "pale-dark" ? "#23262c" : name === "pale-text" ? "#efefef" :
            name === "wallpaper" ? "#919191" : "#172135";
          ["Customer ID 30718", "会议时间 09:45", "Train ticket 8165", "余额 69.80 元", "Check payment status"]
            .forEach((line, i) => ctx.fillText(line, 54, 27 + i * 29));
        }
      }, name);
      await p.screenshot({path: "output/playwright/quality11/" + name + ".png"});
    }
    return { samples: samples.length + extra.length };
  } finally {
    await context.close();
  }
}
