import { encodeTemporaryPNG } from "./canvas";
import { OVERLAY_FONT_FAMILY, wrapParagraph, type MeasureText } from "./overlay-layout";

const padding = 12, fontSize = 16, lineHeight = 24;

function wrapCard(text: string, width: number, measure?: MeasureText, previous?: {start: number; lines: string[]}) {
  const lines = previous?.lines.slice() ?? [];
  let start = previous?.start ?? 0;
  let resume = start;
  let completed = lines.length;
  const paragraphs = text.slice(start).split("\n");
  for (const raw of paragraphs) {
    const paragraph = raw.endsWith("\r") ? raw.slice(0, -1) : raw;
    const offsets: number[] = [];
    const wrapped = wrapParagraph(paragraph, fontSize, Math.max(1, width - padding * 2), measure, 0,
      offset => offsets.push(offset));
    // Reflow the last two lines. The final word can still grow, acquire
    // punctuation or gain a combining mark in the next chunk.
    let keep = Math.max(0, wrapped.length - 2);
    // Several lines can belong to one long URL. Starting from a slash
    // inside it would produce different tokens than a full layout.
    while (keep > 0 && offsets[keep] === offsets[keep - 1]) keep--;
    resume = start + (offsets[keep] ?? 0);
    completed = lines.length + keep;
    if (wrapped.length) lines.push(...wrapped);
    else lines.push("");
    start += raw.length + 1;
  }
  return {
    card: { width, height: Math.max(48, lines.length * lineHeight + padding * 2), padding, fontSize, lineHeight, lines },
    checkpoint: {start: resume, lines: lines.slice(0, completed)}
  };
}

// One cache per selection. Replacements, resizing and a changed measurer
// invalidate it. Only exact prefix appends can reuse the previous layout.
export function createPlainLayout() {
  let source = "";
  let lastWidth = 0;
  let lastMeasure: MeasureText | undefined;
  let checkpoint: ReturnType<typeof wrapCard>["checkpoint"] | undefined;
  return (text: string, width: number, measure?: MeasureText) => {
    const append = width === lastWidth && measure === lastMeasure && text.startsWith(source);
    const result = wrapCard(text, width, measure, append ? checkpoint : undefined);
    checkpoint = result.checkpoint;
    source = text;
    lastWidth = width;
    lastMeasure = measure;
    return result.card;
  };
}

export function layoutPlainTranslation(text: string, width: number, measure?: MeasureText) {
  return wrapCard(text, width, measure).card;
}

export class TranslationImageTooLarge extends Error {}

// A card contains text only. Drop excess DPI before allocating the canvas,
// keeping the full text readable at 1x instead of cropping its last lines.
export function cardImageScale(width: number, height: number, requested: number) {
  const fits = (scale: number) => {
    const w = Math.ceil(width * scale);
    const h = Math.ceil(height * scale);
    return w <= 16384 && h <= 16384 && w * h <= 16_000_000;
  };
  if (fits(requested)) return requested;
  if (fits(1)) return 1;
  throw new TranslationImageTooLarge("Translation image is too large. Copy the text instead.");
}

export function renderPlainTranslationImage(card: ReturnType<typeof layoutPlainTranslation>, requestedScale: number) {
  const scale = cardImageScale(card.width, card.height, requestedScale);
  const canvas = document.createElement("canvas");
  canvas.width = Math.ceil(card.width * scale);
  canvas.height = Math.ceil(card.height * scale);
  const context = canvas.getContext("2d");
  if (!context) return null;
  context.fillStyle = "#ffffff";
  context.fillRect(0, 0, canvas.width, canvas.height);
  context.scale(scale, scale);
  context.font = "400 " + card.fontSize + "px " + OVERLAY_FONT_FAMILY;
  context.fillStyle = "#0f172a";
  context.textAlign = "left";
  context.textBaseline = "middle";
  card.lines.forEach((line, index) => context.fillText(line, card.padding, card.padding + card.lineHeight * (index + 0.5)));
  return encodeTemporaryPNG(canvas);
}
