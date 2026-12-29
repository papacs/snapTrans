import {
  fontSizeForTranslationBlock,
  mapOCRBlockToSelection,
  type OCRBlock,
  type Rect,
  type RuleInsets,
  type Size,
} from "./selection";
import {
  translationForOCRBlock,
  type ParsedTranslationOutput,
  type TranslationDirection,
} from "./translation";

import { standaloneField } from "./numeric-fields";

export const OVERLAY_FONT_FAMILY =
  '"Microsoft YaHei UI", "Microsoft YaHei", "Segoe UI", sans-serif';
export type MeasureText = (text: string, fontSize: number) => number;
export interface SourceRegion {
  key: string;
  indices: number[];
  bounds: Rect;
  availableHeight: number;
  availableWidth?: number;
  fontSize: number;
  emphasized?: boolean;
  kind: "prose" | "label";
  align?: "left" | "right";
  rows?: SourceRegion[];
  multiline?: boolean;
}
export interface OverlayBlock extends SourceRegion {
  sourceBounds: Rect;
  text: string;
  lines: string[];
  lineHeight: number;
  indent: number;
  height: number;
  truncated: boolean;
}
export interface OverlayLayout {
  blocks: OverlayBlock[];
  truncated: boolean;
}

// Keep social identity and OCR-confused counters in the original screenshot.
export function preserveSourceIdentity(text: string): boolean {
  return (
    standaloneField(text) ||
    (/@[A-Za-z0-9_]+/.test(text) && text.length < 90) ||
    /^[^\p{Script=Han}\p{Script=Thai}A-Za-z]*[\d,.]+\s*[kKmM万亿]?\s*$/u.test(text.trim()) ||
    /^[QqlIt\d.,\s]{0,7}\s+\d[\d,.\s万亿kKmM]*$/u.test(text.trim())
  );
}
function prose(text: string, rect: Rect): boolean {
  const value = text.trim();
  return (
    value.length >= 30 ||
    value.split(/\s+/).length >= 5 ||
    (value.length >= 18 &&
      value.split(/\s+/).length >= 3 &&
      rect.width / rect.height >= 5.5) ||
    (/[，。！？：；]/u.test(value) && value.length >= 12)
  );
}
function startsList(text: string): boolean {
  return /^\s*(?:\d+[.)、．]\s*|[•*✓✔✅☑\-]\s*)/u.test(text);
}
function median(values: number[]): number {
  const sorted = [...values].sort((a, b) => a - b);
  return sorted[Math.floor(sorted.length / 2)] ?? 18;
}
function union(a: Rect, b: Rect): Rect {
  const x = Math.min(a.x, b.x),
    y = Math.min(a.y, b.y);
  return {
    x,
    y,
    width: Math.max(a.x + a.width, b.x + b.width) - x,
    height: Math.max(a.y + a.height, b.y + b.height) - y,
  };
}
function overlapsX(a: Rect, b: Rect): boolean {
  return Math.min(a.x + a.width, b.x + b.width) > Math.max(a.x, b.x) + 2;
}

// Adjacent OCR boxes often include a few pixels of shared padding. Compute
// cuts from the original boxes so reversed OCR order and partial translations
// have identical edges. Never take pixels from protected fields.
function trimSharedPadding(entries: { rect: Rect; preserved: boolean }[]): void {
  const trimmed = entries.map(({ rect: a, preserved }) => {
    if (preserved) return a;
    let left = a.x, right = a.x + a.width, top = a.y, bottom = a.y + a.height;
    for (const { rect: b, preserved: fixed } of entries) {
      if (a === b) continue;
      const dx = Math.min(a.x + a.width, b.x + b.width) - Math.max(a.x, b.x);
      const dy = Math.min(a.y + a.height, b.y + b.height) - Math.max(a.y, b.y);
      if (dx <= 0 || dy <= 0) continue;
      const w = Math.min(a.width, b.width), h = Math.min(a.height, b.height);
      // Ignore duplicate detections, nested boxes and ambiguous corners.
      if ((fixed || dx >= w / 2) && dy <= h * .3) {
        if (a.y < b.y) bottom = Math.min(bottom, b.y + (fixed ? 0 : Math.floor(dy / 2)));
        else top = Math.max(top, b.y + b.height - (fixed ? 0 : Math.ceil(dy / 2)));
      } else if (dy >= h / 2 && dx <= Math.min(w * .3, h * .6)) {
        if (a.x < b.x) right = Math.min(right, b.x + (fixed ? 0 : Math.floor(dx / 2)));
        else left = Math.max(left, b.x + b.width - (fixed ? 0 : Math.ceil(dx / 2)));
      }
    }
    return { x: left, y: top, width: right - left, height: bottom - top };
  });
  entries.forEach((entry, index) => { entry.rect = trimmed[index]!; });
}

// Geometry is computed only when OCR/capture changes, never from streamed text.
export function buildSourceRegions(
  blocks: OCRBlock[],
  size: Size,
  markerInsets: number[] = [],
  nativeSelection = false,
  clearSpace?: (bounds: Rect, limit: number, direction: "below" | "right") => number,
  ruleInsets?: (bounds: Rect) => RuleInsets | undefined,
  splitBefore = 0,
): SourceRegion[] {
  const entries = blocks.map((block, index) => {
    const mapped = mapOCRBlockToSelection(block, {
      width: size.width,
      height: size.height,
      x: 0,
      y: 0,
    });
    const inset = Math.min(
      markerInsets[index] ?? 0,
      Math.max(0, mapped.width - 1),
    );
    const right = Math.min(size.width, mapped.x + mapped.width),
      bottom = Math.min(size.height, mapped.y + mapped.height);
    const x = Math.max(0, mapped.x + inset),
      y = Math.max(0, mapped.y);
    const rect = { x, y, width: Math.max(1, right - x), height: Math.max(1, bottom - y) };
    const preserved = !nativeSelection && preserveSourceIdentity(block.text);
    const edges = nativeSelection || preserved ? undefined : ruleInsets?.(rect);
    if (edges) {
      rect.x += edges.left;
      rect.y += edges.top;
      rect.width -= edges.left + edges.right;
      rect.height -= edges.top + edges.bottom;
    }
    return {
      block,
      index,
      rect,
      edges,
      preserved,
      marker: inset > 0,
    };
  });
  const content = entries.filter((e) => !e.preserved);
  // Numbers and handles still occupy space even if we never translate them.
  // A long description beside a price must not join the next table row.
  const hasNeighbor = (rect: Rect) => entries.some(({ rect: other }) =>
    (other.x >= rect.x + rect.width || rect.x >= other.x + other.width) &&
    Math.min(rect.y + rect.height, other.y + other.height) - Math.max(rect.y, other.y) >=
      Math.min(rect.height, other.height) * 0.5);
  // Estimate font size from the original line heights before removing padding.
  const typicalHeight = median(content.map((e) => e.rect.height));
  if (!nativeSelection) trimSharedPadding(entries);
  // Ascenders and descenders vary across cells. Use one font size for
  // comparable rows so the same table doesn't alternate between sizes.
  const cellHeights = content.flatMap(({ edges }) => edges?.inkHeight ? [edges.inkHeight] : []);
  const typicalInk = median(cellHeights);
  const regions: SourceRegion[] = [];
  const sorted = [...content].sort(
    (a, b) => a.rect.y - b.rect.y || a.rect.x - b.rect.x,
  );
  for (const entry of sorted) {
    const previous = regions.at(-1);
    const lastIndex = previous?.indices.at(-1);
    const last = lastIndex === undefined ? undefined : entries[lastIndex];
    const gap = last
      ? entry.rect.y - (last.rect.y + last.rect.height)
      : Infinity;
    const merge =
      previous &&
      last &&
      (last.index < splitBefore) === (entry.index < splitBefore) &&
      previous.kind === "prose" &&
      !entry.marker &&
      !hasNeighbor(last.rect) && !hasNeighbor(entry.rect) &&
      !startsList(entry.block.text) &&
      !/[.!?。！？:：;；]\s*$/u.test(last.block.text) &&
      !last.edges?.bottom && !entry.edges?.top &&
      gap >= -Math.min(last.rect.height, entry.rect.height) * 0.3 &&
      gap <= Math.max(last.rect.height, entry.rect.height) * 0.38 &&
      Math.abs(entry.rect.x - last.rect.x) <=
        Math.max(4, typicalHeight * 0.3) &&
      Math.max(last.rect.height, entry.rect.height) /
        Math.min(last.rect.height, entry.rect.height) <
        1.35 &&
      // A thin separator in a small paragraph gap must survive the union.
      (nativeSelection || !clearSpace || gap <= 0 || clearSpace(last.rect, gap, "below") >= gap) &&
      // Never merge around an intervening heading or a different column.
      !entries.some(
        (other) =>
          other.index !== lastIndex &&
          other.index !== entry.index &&
          other.rect.y > last.rect.y + last.rect.height * 0.4 &&
          other.rect.y < entry.rect.y &&
          overlapsX(other.rect, entry.rect),
      );
    const kind = nativeSelection || (!entry.edges?.inkHeight && prose(entry.block.text, entry.rect)) ? "prose" : "label";
    const height = entry.rect.height;
    const fontHeight =
      height >= typicalHeight * 0.75 && height <= typicalHeight * 1.3
        ? typicalHeight
        : height;
    const ink = entry.edges?.inkHeight;
    const cellInk = ink && cellHeights.length >= 3 && Math.abs(ink - typicalInk) <= typicalInk * .45 ? typicalInk : ink;
    const row: SourceRegion = {
      key: String(entry.index),
      indices: [entry.index],
      bounds: entry.rect,
      availableHeight: height,
      fontSize: Math.max(10, Math.min(26, Math.round(cellInk ? cellInk * 1.25 : fontHeight * .75))),
      align: entry.edges?.align,
      multiline: entry.edges?.multiline,
      kind,
    };
    if (merge) {
      // Retain the original rows while the provider is still streaming.
      // A missing or rejected line must not paint over untranslated text.
      previous.rows ??= [{ ...previous, indices: [...previous.indices] }];
      previous.rows.push(row);
      previous.indices.push(entry.index);
      previous.bounds = union(previous.bounds, entry.rect);
    } else {
      regions.push(row);
    }
  }
  for (const region of regions) {
    const bottom = region.bounds.y + region.bounds.height;
    let nextTop = size.height;
    for (const entry of entries) {
      if (
        region.indices.includes(entry.index) ||
        !overlapsX(region.bounds, entry.rect)
      )
        continue;
      if (entry.rect.y + entry.rect.height > bottom) nextTop = Math.min(nextTop, entry.rect.y);
    }
    let extra = 0;
    if (region.kind === "prose" && !hasNeighbor(region.bounds)) {
      const gap = Math.max(0, nextTop - bottom - 1);
      if (clearSpace && !nativeSelection) {
        // Only borrow space for up to four additional lines. The pixel probe
        // also protects rules and icons which have no corresponding OCR box.
        const limit = Math.floor(Math.min(region.fontSize * 5, gap));
        if (limit > 0) extra = Math.max(0, Math.min(limit, clearSpace(region.bounds, limit, "below")));
      } else {
        extra = Math.min(region.fontSize * 0.8, gap * 0.5);
      }
    }
    region.availableHeight = Math.max(
      1,
      Math.min(size.height - region.bounds.y, region.bounds.height + extra),
    );
  }
  if (clearSpace && !nativeSelection) {
    // Probe the entire right strip, including the corners below the source.
    // Keep room for other regions' potential vertical wraps.
    for (const region of regions) {
      if (region.multiline) continue;
      const { bounds, availableHeight } = region;
      const right = bounds.x + bounds.width;
      let edge = size.width;
      const stopAt = (rect: Rect, height: number) => {
        if (rect.x + rect.width > right && rect.y < bounds.y + availableHeight &&
            rect.y + height > bounds.y) edge = Math.min(edge, rect.x);
      };
      for (const entry of entries) stopAt(entry.rect, entry.rect.height);
      for (const other of regions) stopAt(other.bounds, other.availableHeight);
      const limit = Math.floor(Math.min(region.fontSize * 12, edge - right - 2));
      if (limit <= 0) continue;
      const extra = clearSpace({ ...bounds, height: availableHeight }, limit, "right");
      if (extra > 0) region.availableWidth = bounds.width + Math.min(extra, limit);
    }
  }
  return regions;
}

export const approximateTextWidth: MeasureText = (text, fontSize) =>
  Array.from(text).reduce(
    (sum, char) =>
      sum +
      fontSize *
        (/\s/.test(char)
          ? 0.3
          : /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}，。！？、：；（）]/u.test(
                char,
              )
            ? 1
            : /[A-Z]/.test(char)
              ? 0.65
              : 0.55),
    0,
  );

// Wrap one paragraph. Source offsets let a streaming view retain completed
// lines without deriving character positions from trimmed display strings.
export function wrapParagraph(
  paragraph: string,
  fontSize: number,
  width: number,
  measure: MeasureText = approximateTextWidth,
  indent = 0,
  onLineStart?: (tokenOffset: number) => void,
): string[] {
  const lines: string[] = [];
  let line = "";
  let start = 0;
  const limit = () => lines.length ? width - indent : width;
  const flush = () => {
    if (line.trim()) {
      lines.push(line.trimEnd());
      onLineStart?.(start);
    }
    line = "";
  };
  const tokens = paragraph.matchAll(
    /[+-]?\p{Sc}?\d+(?:[.,:/-]\d+)+%?[，。！？、：；）】》」』”’.,!?;:]*|[A-Za-z0-9]+(?:['’./:@_-][A-Za-z0-9]+)*[，。！？、：；）】》」』”’.,!?;:]*|\s+|[（【《「『“‘]*[^\s]\p{M}*(?:\u200d[^\s]\p{M}*)*[，。！？、：；）】》」』”’.,!?;:]*/gu,
  );
  for (const match of tokens) {
    const token = match[0];
    const offset = match.index;
    if (line && measure(line + token, fontSize) <= limit()) {
      line += token;
      continue;
    }
    if (line) flush();
    if (!token.trim()) continue;
    start = offset;
    // A word that fits the next line needs just one measurement.
    if (measure(token, fontSize) <= limit()) {
      line = token;
      continue;
    }
    for (const part of token.matchAll(/\P{M}\p{M}*(?:\u200d\P{M}\p{M}*)*|\p{M}+/gu)) {
      if (line && measure(line + part[0], fontSize) > limit()) {
        flush();
        // A split word must be retokenized from its original start.
      }
      line += part[0];
    }
  }
  flush();
  return lines;
}

export function wrapOverlayText(
  text: string,
  fontSize: number,
  width: number,
  measure: MeasureText = approximateTextWidth,
  indent = 0,
): string[] {
  return text.split("\n").flatMap(paragraph =>
    wrapParagraph(paragraph, fontSize, width, measure, indent));
}
function ellipsize(
  text: string,
  fontSize: number,
  width: number,
  measure: MeasureText,
): string {
  let value = text.trimEnd();
  while (value && measure(value + "…", fontSize) > width) {
    // Never shorten a visible amount or code by just its last digit.
    value = value.replace(/(?:[A-Za-z]+[-_/]?)?[+-]?\p{Sc}?\d+(?:[.,:/-]\d+)*%?$|\P{M}\p{M}*$|^\p{M}+$/u, "").trimEnd();
  }
  return value + "…";
}
function joinTranslation(parts: string[]): string {
  let result = "";
  for (const part of parts) {
    if (!part.trim()) continue;
    if (
      result &&
      /[A-Za-z0-9.!?;:,)\]]$/.test(result) &&
      /^[A-Za-z0-9]/.test(part)
    )
      result += " ";
    result += part.trim();
  }
  return result;
}
export function layoutTranslations(
  regions: SourceRegion[],
  sources: OCRBlock[],
  parsed: ParsedTranslationOutput,
  direction: TranslationDirection,
  measure: MeasureText = approximateTextWidth,
  // Regions are immutable for a frozen capture. Reuse completed lines while
  // later lines stream; new capture geometry naturally creates new keys.
  cache?: WeakMap<SourceRegion, OverlayBlock>,
): OverlayLayout {
  const blocks: OverlayBlock[] = [];
  for (const region of regions) {
    const parts = region.indices.map((index) =>
      translationForOCRBlock(
        index,
        sources[index]!,
        parsed,
        sources.length,
        direction,
      ),
    );
    const text = joinTranslation(parts);
    if (!text) continue; // Leave source visible until a usable translation arrives.
    if (region.rows && parts.some(part => !part.trim())) {
      blocks.push(...layoutTranslations(region.rows, sources, parsed, direction, measure, cache).blocks);
      continue;
    }
    const cached = cache?.get(region);
    if (cached?.text === text) {
      blocks.push(cached);
      continue;
    }
    // Keep the original anchor and use only as much of the verified
    // strip as this translation needs. The frozen source stays immutable.
    let bounds = region.bounds;
    // Keep a paragraph's original column if it fits. Otherwise use the
    // verified strip before shrinking the font or discarding a line.
    if (region.availableWidth && (region.kind === "label" ||
        region.availableHeight < 2 * region.fontSize ||
        wrapOverlayText(text, region.fontSize, Math.max(1, bounds.width - 2), measure).length *
          Math.round(region.fontSize * 1.25) > region.availableHeight)) {
      const needed = Math.ceil(measure(text, region.fontSize)) + 2;
      if (needed > bounds.width) bounds = { ...bounds, width: Math.min(needed, region.availableWidth) };
    }
    const width = Math.max(1, bounds.width - 2);
    const shortSource = region.indices.length === 1 && !prose(sources[region.indices[0]!]!.text, region.bounds);
    const fitShortText = region.kind === "label" || shortSource;
    let fontSize =
      region.kind === "label" && !region.multiline && !region.emphasized
        ? Math.min(
            region.fontSize,
            fontSizeForTranslationBlock(text, bounds),
          )
        : region.fontSize;
    const minimumFontSize = fitShortText ? 8 : 10;
    fontSize = Math.max(Math.min(minimumFontSize, region.fontSize), fontSize);
    const prefix = text.match(/^(?:\d+[.)、．]|[•*\-])\s+/)?.[0] ?? "";
    let indent = prefix ? Math.min(width * 0.25, measure(prefix, fontSize)) : 0;
    let lineHeight = Math.round(fontSize * 1.25);
    let lines = wrapOverlayText(text, fontSize, width, measure, indent);
    // Short labels must fit the measured glyphs, not the approximate prefit
    // or the surrounding paragraph's typical font size. Prose keeps readable sizing.
    const minFont = fitShortText ? Math.min(8, fontSize) : Math.max(10, region.fontSize - 2);
    const preferSingleLine = fitShortText && !region.multiline && measure(text, minFont) <= width;
    while (
      ((lines.length === 1 ? fontSize : lines.length * lineHeight) > region.availableHeight ||
        (preferSingleLine && lines.length > 1)) &&
      fontSize > minFont
    ) {
      fontSize--;
      lineHeight = Math.round(fontSize * 1.25);
      indent = prefix ? Math.min(width * 0.25, measure(prefix, fontSize)) : 0;
      lines = wrapOverlayText(text, fontSize, width, measure, indent);
    }
    if (lines.length === 1 && fontSize <= region.availableHeight) {
      lineHeight = Math.min(lineHeight, region.availableHeight);
    }
    const capacity = Math.max(
      1,
      Math.floor(region.availableHeight / lineHeight),
    );
    const truncated = lines.length > capacity || lineHeight > region.availableHeight;
    if (lines.length > capacity) {
      lines = lines.slice(0, capacity);
      lines[lines.length - 1] = ellipsize(
        lines.at(-1)!,
        fontSize,
        width - (capacity > 1 ? indent : 0),
        measure,
      );
    }
    const block: OverlayBlock = {
      ...region,
      sourceBounds: region.bounds,
      bounds,
      fontSize,
      text,
      lines,
      lineHeight,
      indent,
      height: Math.max(
        region.bounds.height,
        Math.min(region.availableHeight, lines.length * lineHeight),
      ),
      truncated,
    };
    cache?.set(region, block);
    blocks.push(block);
  }
  return { blocks, truncated: blocks.some((b) => b.truncated) };
}
