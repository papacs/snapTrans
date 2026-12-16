import { expect, it, vi } from "vitest";
import { cardImageScale, createPlainLayout, layoutPlainTranslation, TranslationImageTooLarge } from "./plain-translation";
import { approximateTextWidth } from "./overlay-layout";

it("matches full layout after each appended chunk, width change and replacement", () => {
  const render = createPlainLayout();
  const text = ("#1 งานที่ต้องทำ ยอดรวม 1,250 บาท  👩‍💻 项目计划。\r\n\n" +
    "1.25 USD 2026-12-16  2. 编号 “第二项” https://example.com/a/b_c? " +
    "this-is-a-long-word/with_underscores ").repeat(5);
  for (const width of [88, 212, 483]) {
    for (let i = 1; i < text.length; i += 9) {
      const prefix = text.slice(0, i);
      expect(render(prefix, width)).toEqual(layoutPlainTranslation(prefix, width));
    }
    expect(render(text, width)).toEqual(layoutPlainTranslation(text, width));
  }
  expect(render("替换后的译文\n\n2. 新条目", 483).lines).toEqual(["替换后的译文", "", "2. 新条目"]);
});

it("bounds high DPI cards before allocating pixels without dropping the end of the text", () => {
  expect(cardImageScale(560, 300, 2)).toBe(2);
  expect(cardImageScale(880, 7100, 2)).toBe(1);
  expect(cardImageScale(420, 12000, 1.5)).toBe(1);
  expect(() => cardImageScale(420, 18000, 2)).toThrow(TranslationImageTooLarge);
});

it("reflows only the tail of a growing paragraph and invalidates when fonts change", () => {
  const render = createPlainLayout();
  const measure = vi.fn(approximateTextWidth);
  const text = "Please confirm the amount 1,250.00 元 before paying. ".repeat(120);
  const initial = render(text, 480, measure);
  const calls = measure.mock.calls.length;
  measure.mockClear();
  const next = render(text + "最后一行。", 480, measure);
  expect(next.lines.slice(0, -3)).toEqual(initial.lines.slice(0, next.lines.length - 3));
  expect(measure.mock.calls.length).toBeLessThan(calls / 10);
  const widerFont = (s: string) => s.length * 20;
  expect(render(text, 480, widerFont)).toEqual(layoutPlainTranslation(text, 480, widerFont));
});
