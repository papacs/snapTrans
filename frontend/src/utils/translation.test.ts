import { describe, expect, it } from "vitest";
import {
  detectDirectionForText,
  isLikelyDuplicateTranslation,
  parseTranslationOutput,
  parseRegionTranslation,
  translationForOCRBlock
} from "./translation";
import type { OCRBlock } from "./selection";

const block = (text: string): OCRBlock => ({ text, x: 0, y: 0, width: 0.2, height: 0.1 });

describe("detectDirectionForText", () => {
  it("ignores numeric fields and accounts for kana or hangul in Han selections", () => {
    expect(detectDirectionForText("订单金额 1,250.00 2026-12-16")).toBe("to-en");
    expect(detectDirectionForText("注文番号を確認してください")).toBe("to-zh");
    expect(detectDirectionForText("付款金額 확인 방법")).toBe("to-zh");
  });
  it.each(["ใบแจ้งหนี้", "Total ยอดรวม 1,250 บาท", "合计金额 ยอดรวม"])("targets Chinese for %s", text => {
    expect(detectDirectionForText(text)).toBe("to-zh");
  });
  it("translates Chinese-dominated text to English", () => {
    expect(detectDirectionForText("\u5982\u679c\u5c1a\u672a\u5b89\u88c5 Wails\uff0c\u4e5f\u53ef\u4ee5\u7528\u6a21\u62df\u622a\u56fe")).toBe("to-en");
  });

  it("translates Latin-dominated text to Chinese", () => {
    expect(detectDirectionForText("Neutral\nNegative\nPositive")).toBe("to-zh");
  });

  it("defaults to Chinese for empty text", () => {
    expect(detectDirectionForText("")).toBe("to-zh");
    expect(detectDirectionForText("   ")).toBe("to-zh");
  });

  it("defaults to Chinese for numeric-only text", () => {
    expect(detectDirectionForText("30\n42\n100")).toBe("to-zh");
  });
});

describe("parseRegionTranslation", () => {
  it.each([
    ["Subtotal 83.75", "小计 83.79"],
    ["Order AC-00628", "订单 AX-00628"],
    ["Order AC-00628", "订单 AC-0628"],
    ["Ticket X028", "票号 X082"],
    ["ID 007", "编号 7"],
    ["Total USD 85", "合计 USD 95"],
    ["Due 2026-12-17", "到期日 2026年12月11日"],
    ["Time 16:40", "时间 16:04"],
    ["Balance -$23.40", "余额 $23.40"],
    ["Paid USD 125.55", "已付 EUR 125.55"],
    ["Price 12.99", "价格"],
    ["Tax 15.00", "税 15.00 8.00"],
    ["USD 115.00", "115.10 美元"],
  ])("keeps %s in copy and leaves the screenshot intact on disagreement", (source, candidate) => {
    const blocks = [block("OK"), block(source)];
    const parsed = parseRegionTranslation("[2] " + candidate + "\n[1] 确定", blocks);
    expect(parsed.indexed).toEqual({ 1: "确定", 2: source });
    expect(parsed.retained).toEqual(new Set([1]));
    expect(translationForOCRBlock(1, blocks[1], parsed, 2)).toBe("");
    expect(translationForOCRBlock(0, blocks[0], parsed, 2)).toBe("确定");
  });

  it("unblocks complete values on later tokens and respects the latest repair", () => {
    const blocks = [block("Total 1,234.50"), block("Due 2026/12/17")];
    const partial = "[1] 合计 1234.";
    expect(parseRegionTranslation(partial, blocks).retained?.has(0)).toBe(true);
    const parsed = parseRegionTranslation(partial + "５０\n[2] 到期日 2026-12-18\n[2] 到期日 2026年12月17日", blocks);
    expect(parsed.retained).toBeUndefined();
    expect(parsed.indexed[1]).toBe("合计 1234.５０");
    expect(parsed.indexed[2]).toBe("到期日 2026年12月17日");
  });

  it("distinguishes unnumbered prices, times and dates from protocol indices", () => {
    const blocks = ["12.50", "12:30", "2026-12-17", "Ship 2 items"].map(block);
    const parsed = parseRegionTranslation("13.50\n12:30\n2026-12-17\n发两件", blocks);
    expect(parsed.hasIndexedEntries).toBe(false);
    expect(parsed.lines).toEqual(["12.50", "12:30", "2026-12-17", "发两件"]);
  });
});

describe("parseTranslationOutput", () => {
  it("only overlays Thai text when the target is Thai", () => {
    const parsed = parseTranslationOutput("[1] ยอดรวม 1,250 บาท\n[2] Total\n[3] 总金额\n[4] ๑๒๓", 4);
    const labels = ["Total", "Total", "Total", "123"].map((source, i) =>
      translationForOCRBlock(i, block(source), parsed, 4, "to-th"));
    expect(labels).toEqual(["ยอดรวม 1,250 บาท", "", "", ""]);
  });

  it("preserves legitimate Begin and End labels while filtering explicit delimiters", () => {
    const parsed = parseTranslationOutput("[1] Begin\n[2] End\n[3] ---END---\n[4] OCR_TEXT_END", 4);
    expect(parsed.indexed).toEqual({ 1: "Begin", 2: "End" });
    expect(translationForOCRBlock(1, block("结束"), parsed, 4, "to-en")).toBe("End");
  });

  it("cleans quoted wire lines and empty bodies without removing a single-colon label", () => {
    const parsed = parseTranslationOutput('"[1] 译文"\n[2] ""\n[3] ```\n[4] "OCR_TEXT_BEGIN"\n[5] "---END---"\n[6] Begin:', 6);
    expect(parsed.indexed).toEqual({ 1: "译文", 6: "Begin:" });
  });

  it("does not map incomplete or out-of-range region IDs to positional source rows", () => {
    const partial = parseTranslationOutput("[1]\n第二行", 2);
    expect(partial.hasIndexedEntries).toBe(true);
    expect(translationForOCRBlock(1, block("Second"), partial, 2)).toBe("");
    const ranged = parseTranslationOutput("[99] 额外内容\n[1] 第一行\n[4] 额外内容\n[2", 3);
    expect(ranged.indexed).toEqual({ 1: "第一行" });
    expect(ranged.lines).toEqual(["第一行"]);
  });

  it("keeps adjacent indexed rows separate across CR-only line endings", () => {
    const parsed = parseTranslationOutput("[1]\n[2] 第二行\r[3] 第三行", 3);
    expect(parsed.indexed).toEqual({ 2: "第二行", 3: "第三行" });
    expect(parsed.lines).toEqual(["第二行", "第三行"]);
  });

  it("preserves plain-image continuation lines without a region limit", () => {
    const parsed = parseTranslationOutput("1. First step\nKeep this continuation.\n2. Second step");
    expect(parsed.lines).toEqual(["First step", "Keep this continuation.", "Second step"]);
  });

  it.each([
    ["张三，你好", "Hi 张三,"],
    ["王小明先生", "Mr 王小明"],
    ["请联系李明，确认明天的会议", "Contact 李明 about tomorrow's meeting."],
  ])("preserves source names in English translations of %s", (source, translated) => {
    const parsed = parseTranslationOutput("[1] " + translated);
    expect(translationForOCRBlock(0, block(source), parsed, 1, "to-en")).toBe(translated);
  });

  it.each([
    ["打开 API 设置", "打开 API 设置"],
    ["你好 OpenAI", "你好 OpenAI"],
    ["聪，你好", "Hello 张三"],
  ])("rejects untranslated Chinese or invented names in %s", (source, translated) => {
    expect(translationForOCRBlock(0, block(source), parseTranslationOutput("[1] " + translated), 1, "to-en")).toBe("");
  });
  it("strips leaked OCR delimiters and preserves numbered translation mapping", () => {
    const parsed = parseTranslationOutput("OCR_TEXT_BEGIN\n[1] \u5341\u5927\u70ed\u95e8\u6a21\u578b\n[3] \u4e2d\u6027\nOCR_TEXT_END");

    expect(parsed.lines).toEqual(["\u5341\u5927\u70ed\u95e8\u6a21\u578b", "\u4e2d\u6027"]);
    expect(parsed.indexed[1]).toBe("\u5341\u5927\u70ed\u95e8\u6a21\u578b");
    expect(parsed.indexed[3]).toBe("\u4e2d\u6027");
  });

  it("does not trust missing, numeric, delimiter, or unchanged replacements", () => {
    const parsed = parseTranslationOutput("[1] \u5341\u5927\u70ed\u95e8\u6a21\u578b\n[2] 30\n[3] OCR_TEXT_BEGIN\n[4] DeepSeek V4 Pro");

    expect(translationForOCRBlock(0, block("Top 10 Model Popularity"), parsed, 4)).toBe("\u5341\u5927\u70ed\u95e8\u6a21\u578b");
    expect(translationForOCRBlock(1, block("30"), parsed, 4)).toBe("");
    expect(translationForOCRBlock(2, block("Neutral"), parsed, 4)).toBe("");
    expect(translationForOCRBlock(3, block("DeepSeek V4 Pro"), parsed, 4)).toBe("");
  });

  it("rejects noisy replacements that are not written in the target language", () => {
    const toChinese = parseTranslationOutput("[1] [1] 2 LiteLLM");
    const toEnglish = parseTranslationOutput("[1] [1] 登录");

    expect(translationForOCRBlock(0, block("LiteLLM"), toChinese, 1, "to-zh")).toBe("");
    expect(translationForOCRBlock(0, block("登录"), toEnglish, 1, "to-en")).toBe("");
  });

  it("falls back to positional lines only when the line count matches the OCR block count", () => {
    const parsed = parseTranslationOutput("\u4e2d\u6027\n\u8d1f\u9762\n\u6b63\u9762");

    expect(translationForOCRBlock(1, block("Negative"), parsed, 3)).toBe("\u8d1f\u9762");
    expect(translationForOCRBlock(1, block("Negative"), parsed, 4)).toBe("");
  });

  it("keeps unchanged lines that are already in the target language", () => {
    const parsed = parseTranslationOutput(
      "[1] \u5982\u679c\u5c1a\u672a\u5b89\u88c5 Wails\uff0c\u4f60\u53ef\u4ee5\u9884\u89c8\u524d\u7aef\n[2] If Wails is not installed yet"
    );

    expect(
      translationForOCRBlock(
        0,
        block("\u5982\u679c\u5c1a\u672a\u5b89\u88c5 Wails\uff0c\u4f60\u53ef\u4ee5\u9884\u89c8\u524d\u7aef"),
        parsed,
        2,
        "to-zh"
      )
    ).toBe("\u5982\u679c\u5c1a\u672a\u5b89\u88c5 Wails\uff0c\u4f60\u53ef\u4ee5\u9884\u89c8\u524d\u7aef");
    expect(translationForOCRBlock(1, block("If Wails is not installed yet"), parsed, 2, "to-zh")).toBe("");
    expect(
      translationForOCRBlock(
        0,
        block("\u5982\u679c\u5c1a\u672a\u5b89\u88c5 Wails\uff0c\u4f60\u53ef\u4ee5\u9884\u89c8\u524d\u7aef"),
        parsed,
        2,
        "to-en"
      )
    ).toBe("");
    expect(translationForOCRBlock(1, block("If Wails is not installed yet"), parsed, 2, "to-en")).toBe(
      "If Wails is not installed yet"
    );
  });
});

describe("isLikelyDuplicateTranslation", () => {
  it("detects adjacent paraphrases of the same translated paragraph", () => {
    expect(
      isLikelyDuplicateTranslation(
        "\u6211\u5e0c\u671b\u80fd\u591f\u5ba1\u8ba1\u6d41\u7a0b\u4e0e\u7ed3\u679c\uff0c\u7528\u4e8e\u8c03\u8bd5\u53ca\u5b9a\u671f\u9a8c\u8bc1\u6a21\u578b\u8f93\u51fa\u3002\u56e0\u6b64\u7ed3\u679c\u8bb0\u5f55\u5728 Google Sheet \u4e2d\uff0c\u53ef\u67e5\u770b\u63d0\u53ca\u7279\u5b9a\u6a21\u578b\u7684\u8bc4\u8bba ID \u53ca\u6a21\u578b\u5224\u5b9a\u7684\u60c5\u611f\u503e\u5411\u3002",
        "\u6211\u5e0c\u671b\u80fd\u591f\u5ba1\u8ba1\u6d41\u7a0b\u548c\u7ed3\u679c\uff0c\u7528\u4e8e\u8c03\u8bd5\u4ee5\u53ca\u5076\u5c14\u5bf9\u6a21\u578b\u8f93\u51fa\u8fdb\u884c\u5408\u7406\u6027\u68c0\u67e5\u3002\u56e0\u6b64\uff0c\u7ed3\u679c\u4f1a\u8bb0\u5f55\u5230 Google \u8868\u683c\u4e2d\uff0c\u4f60\u53ef\u4ee5\u770b\u5230\u63d0\u53ca\u7279\u5b9a\u6a21\u578b\u7684\u8bc4\u8bba ID \u4ee5\u53ca\u6a21\u578b\u5224\u65ad\u51fa\u7684\u60c5\u611f\u503e\u5411\u3002"
      )
    ).toBe(true);
  });

  it("does not collapse distinct numbered process steps", () => {
    expect(
      isLikelyDuplicateTranslation(
        "2. \u63d0\u793a\u4e00\u4e2a LLM \u7b5b\u9009\u51fa\u6807\u9898\u6d89\u53ca LLM \u6216\u7f16\u7801\u7684\u5e16\u5b50\u3002",
        "3. \u5bf9\u6bcf\u7bc7\u5e16\u5b50\uff0c\u5c06\u6807\u9898\u548c\u8bc4\u8bba\u53d1\u9001\u81f3 Gemini \u8fdb\u884c\u8bc4\u4f30\u3002"
      )
    ).toBe(false);
  });
});
