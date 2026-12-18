import { describe, expect, it, vi } from "vitest";
import {
  blankSpaceAfter,
  overlayPalette,
  selectedTextPalette,
	clampPointToBounds,
	fitTranslationFontSize,
	fontSizeForOCRBlock,
  fontSizeForTranslationBlock,
  mapCssRectToImageRect,
  mapOCRBlockToSelection,
  normalizeResultBox,
  normalizeRect,
  ocrScaleForRect,
  sampleCanvasColor,
	sampleCanvasColors,
	selectionBadgePosition,
  shouldUseFlowTranslationLayout,
  translationPaletteForColor,
  translationPaletteForLuminance,
  wrapTranslationText
} from "./selection";

describe("normalizeRect", () => {
  it("returns positive dimensions when dragging from bottom-right to top-left", () => {
    expect(normalizeRect({ x: 320, y: 240 }, { x: 120, y: 90 })).toEqual({
      x: 120,
      y: 90,
      width: 200,
      height: 150
    });
  });

  it("keeps zero-width drags normalized without negative values", () => {
    expect(normalizeRect({ x: 40, y: 80 }, { x: 40, y: 10 })).toEqual({
      x: 40,
      y: 10,
      width: 0,
      height: 70
    });
  });
});

describe("capture pointer helpers", () => {
	it("clamps pointer coordinates to the capture surface", () => {
		expect(clampPointToBounds({ x: -40, y: 760 }, { width: 1280, height: 720 })).toEqual({
			x: 0,
			y: 720
		});
	});

	it("places the size badge above the selection when space is available", () => {
		expect(
			selectionBadgePosition(
				{ x: 120, y: 80, width: 320, height: 160 },
				{ width: 1280, height: 720 }
			)
		).toEqual({ x: 120, y: 48 });
	});

	it("moves the size badge below a selection near the top edge", () => {
		expect(
			selectionBadgePosition(
				{ x: 1240, y: 4, width: 32, height: 24 },
				{ width: 1280, height: 720 }
			)
		).toEqual({ x: 1184, y: 36 });
	});
});

describe("mapCssRectToImageRect", () => {
  it("clamps both physical edges when DPI metadata is present", () => {
    expect(mapCssRectToImageRect(
      { x: 900, y: 500, width: 400, height: 300 },
      { width: 1000, height: 600 },
      { width: 2000, height: 1200 },
      [{ x: 0, y: 0, width: 1000, height: 600, scale: 2 }],
    )).toEqual({ x: 1800, y: 1000, width: 200, height: 200 });
  });
  it("maps CSS coordinates to source image pixels for high DPI screenshots", () => {
    expect(
      mapCssRectToImageRect(
        { x: 100, y: 50, width: 300, height: 150 },
        { width: 1280, height: 720 },
        { width: 2560, height: 1440 }
      )
    ).toEqual({ x: 200, y: 100, width: 600, height: 300 });
  });

  it("clamps selections that extend beyond the visible canvas", () => {
    expect(
      mapCssRectToImageRect(
        { x: 900, y: 500, width: 400, height: 300 },
        { width: 1000, height: 600 },
        { width: 2000, height: 1200 }
      )
    ).toEqual({ x: 1800, y: 1000, width: 200, height: 200 });
  });

  it.each([
    [2256, 1504, 1.75], [1920, 1080, 2.25], [2560, 1440, 1.5],
    [1366, 768, 1.25], [1080, 1920, 1.75], [3840, 2160, 2]
  ])("maps all edges of a %dx%d canvas at %sx using its actual pixels", (width, height, scale) => {
    const css = { width: Math.round(width / scale), height: Math.round(height / scale) };
    const image = { width, height };
    const displays = [{ x: 0, y: 0, ...css, scale }];
    const full = mapCssRectToImageRect({ x: 0, y: 0, ...css }, css, image, displays);
    expect(full).toEqual({ x: 0, y: 0, ...image });
    for (const split of [1, 67, 301, css.width - 17]) {
      const left = mapCssRectToImageRect({ x: 0, y: 0, width: split, height: css.height }, css, image, displays);
      const right = mapCssRectToImageRect({ x: split, y: 0, width: css.width - split, height: css.height }, css, image, displays);
      expect(left.width).toBe(Math.round(split * width / css.width));
      expect(right.x).toBe(left.width);
      expect(left.width + right.width).toBe(width);
    }
  });

  it("uses per-display DPI scales when display metadata is present", () => {
    const displays = [
      { x: 0, y: 0, width: 1920, height: 1080, scale: 1.5 },
      { x: 1920, y: 0, width: 1280, height: 1080, scale: 1.0 }
    ];
    const cssSize = { width: 3200, height: 1080 };
    const imageSize = { width: 4160, height: 1620 };

    const withinPrimary = mapCssRectToImageRect(
      { x: 960, y: 270, width: 480, height: 270 },
      cssSize,
      imageSize,
      displays
    );

    expect(withinPrimary).toEqual({ x: 1440, y: 405, width: 720, height: 405 });

    const withinSecondary = mapCssRectToImageRect(
      { x: 2880, y: 270, width: 320, height: 270 },
      cssSize,
      imageSize,
      displays
    );

    expect(withinSecondary).toEqual({ x: 2880, y: 270, width: 320, height: 270 });
  });

  it("falls back to ratio mapping when display metadata is absent", () => {
    expect(
      mapCssRectToImageRect(
        { x: 100, y: 50, width: 300, height: 150 },
        { width: 1280, height: 720 },
        { width: 2560, height: 1440 },
        []
      )
    ).toEqual({ x: 200, y: 100, width: 600, height: 300 });
  });
});

describe("normalizeResultBox", () => {
  it("keeps the result box anchored to the selected region", () => {
    const box = normalizeResultBox(
      { x: 120, y: 220, width: 260, height: 80 },
      { width: 900, height: 700 }
    );

    expect(box).toEqual({ x: 120, y: 220, width: 260, height: 80 });
  });

  it("only clamps the result box when the selected region would leave the viewport", () => {
    const box = normalizeResultBox(
      { x: 380, y: 690, width: 90, height: 45 },
      { width: 433, height: 721 }
    );

    expect(box.x).toBeLessThanOrEqual(337);
    expect(box.y).toBeLessThanOrEqual(668);
    expect(box.width).toBeGreaterThanOrEqual(90);
    expect(box.height).toBeGreaterThanOrEqual(45);
  });
});

describe("ocrScaleForRect", () => {
  it("upscales small text crops before OCR", () => {
    expect(ocrScaleForRect({ x: 0, y: 0, width: 60, height: 18 })).toBeGreaterThan(1);
  });

  it("keeps large crops at native scale", () => {
    expect(ocrScaleForRect({ x: 0, y: 0, width: 640, height: 240 })).toBe(1);
  });
});

describe("mapOCRBlockToSelection", () => {
  it("maps normalized OCR block coordinates back into the selected CSS region", () => {
    expect(
      mapOCRBlockToSelection(
        { text: "Positive", x: 0.62, y: 0.2, width: 0.18, height: 0.36 },
        { x: 148, y: 26, width: 452, height: 52 }
      )
    ).toEqual({ x: 428, y: 36, width: 81, height: 19 });
  });

  it("sizes inline translations from the OCR block height", () => {
    expect(fontSizeForOCRBlock({ text: "Positive", x: 0, y: 0, width: 0.2, height: 0.36 }, 52)).toBe(18);
  });

  it("keeps short legend translations readable", () => {
    expect(fontSizeForTranslationBlock("\u6b63\u9762", { x: 0, y: 0, width: 81, height: 19 })).toBe(16);
  });

  it("reduces long title translations to fit their original text box", () => {
    expect(
      fontSizeForTranslationBlock("\u70ed\u95e8\u6a21\u578b\u7684\u603b\u63d0\u53ca\u6b21\u6570\u4e0e\u7528\u6237\u60c5\u611f\u5206\u6790", {
        x: 0,
        y: 0,
        width: 420,
        height: 24
      })
    ).toBeLessThanOrEqual(17);
  });

  it("shrinks wrapped translations until they fit the available region height", () => {
    const text = "\u8fd9\u662f\u4e00\u4e2a\u5185\u5bb9\u8f83\u5bc6\u96c6\u7684\u7ffb\u8bd1\u7ed3\u679c\uff0c\u9700\u8981\u540c\u65f6\u53c2\u8003\u9009\u533a\u7684\u5bbd\u5ea6\u548c\u9ad8\u5ea6\u6765\u81ea\u52a8\u7f29\u5c0f\u5b57\u4f53\uff0c\u907f\u514d\u5185\u5bb9\u88ab\u906e\u6321\u6216\u51fa\u73b0\u6eda\u52a8\u6761\u3002";
    const rect = { x: 0, y: 0, width: 240, height: 54 };
    const fontSize = fitTranslationFontSize(text, rect, 20, 1.3);
    const lineHeight = Math.round(fontSize * 1.3);
    const wrappedHeight = wrapTranslationText(text, fontSize, rect.width).length * lineHeight;

    expect(fontSize).toBeLessThan(20);
    expect(wrappedHeight).toBeLessThanOrEqual(rect.height);
  });
});

describe("shouldUseFlowTranslationLayout", () => {
  it("keeps dense navigation and form controls in their original rows", () => {
    const blocks = [
      { text: "All Models", x: 0.01, y: 0.04, width: 0.07, height: 0.08 },
      { text: "Add Model", x: 0.09, y: 0.04, width: 0.07, height: 0.08 },
      { text: "LLM Credentials", x: 0.17, y: 0.04, width: 0.12, height: 0.08 },
      { text: "Pass-Through Endpoints", x: 0.3, y: 0.04, width: 0.16, height: 0.08 },
      { text: "Health Status", x: 0.47, y: 0.04, width: 0.1, height: 0.08 },
      { text: "Model Retry Settings", x: 0.58, y: 0.04, width: 0.14, height: 0.08 },
      {
        text: "To access these models: Create a Virtual Key without selecting a team on the Virtual Keys page",
        x: 0.02,
        y: 0.58,
        width: 0.78,
        height: 0.12
      }
    ];

    expect(shouldUseFlowTranslationLayout(blocks)).toBe(false);
  });

  it("uses flow layout for paragraph-like rows", () => {
    const blocks = [
      {
        text: "The space of AI-assisted coding is evolving rapidly.",
        x: 0.02,
        y: 0.04,
        width: 0.82,
        height: 0.12
      },
      {
        text: "Each day, this pipeline reviews new discussions and records the results.",
        x: 0.02,
        y: 0.22,
        width: 0.88,
        height: 0.12
      }
    ];

    expect(shouldUseFlowTranslationLayout(blocks)).toBe(true);
  });

  it("keeps vertically stacked form labels and helper text in place", () => {
    const blocks = [
      { text: "LiteLLM", x: 0.38, y: 0.09, width: 0.12, height: 0.05 },
      { text: "Login", x: 0.41, y: 0.17, width: 0.07, height: 0.04 },
      { text: "Access your LiteLLM Admin UI.", x: 0.36, y: 0.23, width: 0.2, height: 0.03 },
      { text: "Default Credentials", x: 0.3, y: 0.31, width: 0.15, height: 0.04 },
      {
        text: "By default, Username is admin and Password is your set LiteLLM Proxy MASTER_KEY",
        x: 0.3,
        y: 0.37,
        width: 0.34,
        height: 0.07
      },
      {
        text: "Need to setup UI credentials or SSO? Check the documentation.",
        x: 0.3,
        y: 0.48,
        width: 0.3,
        height: 0.06
      },
      { text: "Username", x: 0.25, y: 0.58, width: 0.08, height: 0.03 },
      { text: "admin", x: 0.26, y: 0.63, width: 0.06, height: 0.03 },
      { text: "Password", x: 0.25, y: 0.7, width: 0.08, height: 0.03 },
      { text: "Login", x: 0.42, y: 0.8, width: 0.05, height: 0.04 },
      { text: "Login with SSO", x: 0.38, y: 0.89, width: 0.13, height: 0.04 }
    ];

    expect(shouldUseFlowTranslationLayout(blocks)).toBe(false);
  });
});

describe("translationPaletteForLuminance", () => {
  it("uses light text on dark screenshot regions", () => {
    const palette = translationPaletteForLuminance(0.12);

    expect(palette.color).toBe("#f8fafc");
    expect(palette.backgroundColor).toBe("rgba(31, 31, 31, 1)");
  });

  it("uses dark text on light screenshot regions", () => {
    const palette = translationPaletteForLuminance(0.82);

    expect(palette.color).toBe("#0f172a");
    expect(palette.backgroundColor).toBe("rgba(209, 209, 209, 1)");
  });
});

describe("translationPaletteForColor", () => {
  it("uses the sampled original background color for dark regions", () => {
    const palette = translationPaletteForColor({ red: 19, green: 25, blue: 39, luminance: 0.1 });

    expect(palette.backgroundColor).toBe("rgba(19, 25, 39, 1)");
    expect(palette.color).toBe("#f8fafc");
    expect(palette.boxShadow).toBe("none");
  });
});

describe("sampleCanvasColors", () => {
  it("keeps a right-aligned label against the inside of a ruled cell", () => {
    const width = 120, height = 28;
    const data = new Uint8ClampedArray(width * height * 4).fill(255);
    for (let y = 0; y < height; y++) {
      for (let x = 0; x < width; x++) {
        if (x === width - 1 || y === height - 1 || (y >= 8 && y < 20 && x >= 82 && x < 110)) {
          data.set([20, 35, 52, 255], (y * width + x) * 4);
        }
      }
    }
    const canvas = {
      width, height, getBoundingClientRect: () => ({ width, height, left: 0, top: 0 }),
      getContext: () => ({ getImageData: () => ({ width, height, data }) }),
    } as unknown as HTMLCanvasElement;
    const { insets } = sampleCanvasColors(canvas, {x: 0, y: 0, width, height});
    expect(insets).toMatchObject({ align: "right", right: 9, bottom: 1, inkHeight: 12 });
  });
  it.each([1, 1.25, 1.5, 1.75, 2])("finds dark table edges at %sx and ignores short strokes", (dpi) => {
    const rect = { x: 0, y: 0, width: 80, height: 20 };
    const width = rect.width * dpi, height = rect.height * dpi;
    const data = new Uint8ClampedArray(width * height * 4);
    const canvas = {
      width, height, getBoundingClientRect: () => ({ ...rect, left: 0, top: 0 }),
      getContext: () => ({ getImageData: () => ({ width, height, data }) }),
    } as unknown as HTMLCanvasElement;
    for (let y = 0; y < height; y++) {
      for (let x = 0; x < width; x++) {
        const line = x === 0 || x === width - 1 || y === height - 1;
        const stroke = y === 1 && x > 4 && x < width / 2;
        data.set(line ? [78, 87, 105, 255] : stroke ? [228, 228, 228, 255] : [25, 29, 36, 255], 4 * (y * width + x));
      }
    }
    expect(sampleCanvasColors(canvas, rect).insets).toEqual({ left: 1, right: 1, top: 0, bottom: 1 });
  });
  it("keeps legible colors and rejects weak or equally bright foreground pixels", () => {
    const gray = (v: number) => ({red:v, green:v, blue:v, luminance:v/255});
    expect(overlayPalette(gray(250), gray(210)).color).toBe("#0f172a");
    expect(overlayPalette(gray(120), gray(152)).color).toBe("#000000");
    expect(overlayPalette(gray(24), gray(229)).color).toBe("rgb(229, 229, 229)");
    expect(overlayPalette(gray(230), {red: 255, green: 210, blue: 50, luminance: .8}).color).toBe("#0f172a");
  });

  it("stops before icons and separators in CSS coordinates at mixed scaling", () => {
    const bg = { red: 255, green: 255, blue: 255, luminance: 1 };
    const rect = { x: 10, y: 5, width: 20, height: 10 };
    for (const dpi of [1, 1.25, 1.5, 1.75, 2]) {
      const width = 20 * dpi, height = 24 * dpi;
      const data = new Uint8ClampedArray(width * height * 4).fill(255);
      const canvas = {
        width: 100 * dpi, height: 100 * dpi,
        getBoundingClientRect: () => ({left: 0, top: 0, width: 100, height: 100}),
        getContext: () => ({ getImageData: () => ({ data, width, height }) }),
      } as unknown as HTMLCanvasElement;
      expect(blankSpaceAfter(canvas, rect, 24, bg, "below")).toBe(24);
      expect(blankSpaceAfter(canvas, rect, 20, bg, "right")).toBe(20);
      data[16*dpi * 4] = 0;
      data[((height - 1) * width + 8*dpi) * 4] = 249;
      expect(blankSpaceAfter(canvas, rect, 20, bg, "right")).toBe(4);
      data.fill(255);
      data[12*dpi * width * 4] = 0;
      expect(blankSpaceAfter(canvas, rect, 24, bg, "below")).toBe(11);
      data[3] = 0;
      expect(blankSpaceAfter(canvas, rect, 24, bg, "below")).toBe(0);
      expect(blankSpaceAfter(canvas, rect, 20, bg, "right")).toBe(0);
    }
    expect(blankSpaceAfter(null, rect, 24, bg, "below")).toBe(0);
  });

  it("checks the actual selected-text background before using source ink", () => {
    const sampled = { background: { red: 25, green: 25, blue: 25, luminance: .1 }, foreground: null };
    const faint = selectedTextPalette({ background: "#ffffff", foreground: "#f8f8f8" }, sampled);
    expect(faint.backgroundColor).toBe("rgba(255, 255, 255, 1)");
    expect(faint.color).toBe("#0f172a");
    expect(selectedTextPalette({ background: "#ffffff" }, sampled).color).toBe("#0f172a");
    expect(selectedTextPalette({ background: "#ffffff", foreground: "#172033" }, sampled).color).toBe("rgb(23, 32, 51)");
    expect(selectedTextPalette({ background: "invalid", foreground: "#141414" }, sampled).color).toBe("#f8fafc");
  });

  it("keeps exact medians for solid areas, ties and transparent pixels", () => {
    const data = new Uint8ClampedArray(1024 * 4);
    for (let i = 0; i < 1024; i++) data.set(i < 513 ? [18, 25, 44, 255] : [222, 221, 220, 255], 4 * i);
    const rect = { x: 0, y: 0, width: 64, height: 16 };
    const canvas = { ...rect, getBoundingClientRect: () => ({ ...rect, left: 0, top: 0 }),
      getContext: () => ({ getImageData: () => ({ data }) }) } as unknown as HTMLCanvasElement;
    expect(sampleCanvasColor(canvas, rect)).toMatchObject({ red: 18, green: 25, blue: 44 });
    data.set([222, 221, 220, 255], 512 * 4);
    expect(sampleCanvasColor(canvas, rect)).toMatchObject({ red: 120, green: 123, blue: 132 });
    data[7] = 0;
    expect(sampleCanvasColor(canvas, rect)).toMatchObject({ red: 222, green: 221, blue: 220 });
  });

  it("reads one rectangle and keeps the previous sorted medians and foreground", () => {
    // Include odd/even populations, ties, and alpha values on both sides of 5%.
    for (const size of [1, 2, 5, 7, 19, 64, 513, 4096]) {
      const pixels = Array.from({ length: size }, (_, i) => {
        const red = (i * 31 + 235) % 256, green = (i * 137 + 33) % 256, blue = (i * 7) % 256;
        const alpha = [255, 13, 12, 0, 128][i % 5];
        return { red, green, blue, alpha,
          luminance: 0.2126 * (red / 255) + 0.7152 * (green / 255) + 0.0722 * (blue / 255) };
      });
      const visible = pixels.filter(p => p.alpha / 255 > 0.05);
      function median(key: "red" | "blue" | "green" | "luminance") {
        const values = visible.map(p => p[key]).sort((a, b) => a - b);
        return (values[Math.floor((values.length - 1) / 2)] + values[Math.floor(values.length / 2)]) / 2;
      }
      const bg = { red: median("red"), green: median("green"), blue: median("blue"), luminance: median("luminance") };
      const distance = (p: typeof bg) => Math.sqrt((p.red - bg.red) ** 2 + (p.green - bg.green) ** 2 + (p.blue - bg.blue) ** 2);
      const fg = visible.filter(p => distance(p) >= 55 || Math.abs(p.luminance - bg.luminance) >= 0.18)
        .sort((a, b) => distance(b) - distance(a))[0];
      const data = new Uint8ClampedArray(pixels.flatMap(p => [p.red, p.green, p.blue, p.alpha]));
      const read = vi.fn(() => ({ data }));
      const bounds = { x: 0, y: 0, width: size, height: 1 };
      const canvas = { ...bounds, getBoundingClientRect: () => ({ ...bounds, left: 0, top: 0 }),
        getContext: () => ({ getImageData: read }) } as unknown as HTMLCanvasElement;
      const result = sampleCanvasColors(canvas, bounds);
      expect(read).toHaveBeenCalledTimes(1);
      expect(result.background).toEqual(bg);
      expect(result.foreground).toEqual(fg ? { red: fg.red, green: fg.green, blue: fg.blue, luminance: fg.luminance } : null);
    }
  });

  it("returns two empty samples for transparent or unreadable pixels", () => {
    const bounds = { x: 0, y: 0, width: 1, height: 1 };
    const read = vi.fn(() => ({ data: new Uint8ClampedArray([240, 80, 10, 12]) }));
    const canvas = { ...bounds, getBoundingClientRect: () => ({ ...bounds, left: 0, top: 0 }),
      getContext: () => ({ getImageData: read }) } as unknown as HTMLCanvasElement;
    const empty = { background: null, foreground: null };
    expect(sampleCanvasColors(canvas, bounds)).toEqual(empty);
    read.mockImplementation(() => { throw new Error("cannot read pixels"); });
    expect(sampleCanvasColors(canvas, bounds)).toEqual(empty);
    expect(sampleCanvasColors(null, bounds)).toEqual(empty);
  });
});

describe("sampleCanvasColor", () => {
  it("uses the dominant background color instead of averaging bright text pixels into gray", () => {
    const canvas = {
      width: 4,
      height: 1,
      getBoundingClientRect: () => ({ left: 0, top: 0, width: 4, height: 1 }),
      getContext: () => ({
        getImageData: () => ({
          data: new Uint8ClampedArray([
            20, 24, 32, 255,
            22, 26, 34, 255,
            24, 28, 36, 255,
            250, 250, 250, 255
          ])
        })
      })
    } as unknown as HTMLCanvasElement;

    const sampled = sampleCanvasColor(canvas, { x: 0, y: 0, width: 4, height: 1 });

    expect(sampled?.red).toBeLessThan(30);
    expect(sampled?.green).toBeLessThan(34);
    expect(sampled?.blue).toBeLessThan(42);
  });

  it("samples bright source text color separately from the dominant dark background", () => {
    const canvas = {
      width: 8,
      height: 1,
      getBoundingClientRect: () => ({ left: 0, top: 0, width: 8, height: 1 }),
      getContext: () => ({
        getImageData: () => ({
          data: new Uint8ClampedArray([
            28, 29, 36, 255,
            30, 31, 38, 255,
            29, 30, 37, 255,
            31, 32, 39, 255,
            255, 83, 22, 255,
            250, 91, 30, 255,
            30, 31, 38, 255,
            29, 30, 37, 255
          ])
        })
      })
    } as unknown as HTMLCanvasElement;

    const { foreground } = sampleCanvasColors(canvas, { x: 0, y: 0, width: 8, height: 1 });

    expect(foreground?.red).toBeGreaterThan(240);
    expect(foreground?.green).toBeGreaterThan(75);
    expect(foreground?.green).toBeLessThan(100);
    expect(foreground?.blue).toBeLessThan(40);
  });
});

describe("wrapTranslationText", () => {
  it("keeps short labels on one line", () => {
    expect(wrapTranslationText("\u6b63\u9762", 16, 81)).toEqual(["\u6b63\u9762"]);
  });

  it("wraps long translations so they can be drawn completely inside narrow regions", () => {
    expect(wrapTranslationText("\u70ed\u95e8\u6a21\u578b\u7684\u603b\u63d0\u53ca\u6b21\u6570", 12, 72).length).toBeGreaterThan(1);
  });
});
