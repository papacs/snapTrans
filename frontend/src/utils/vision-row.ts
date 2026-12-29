import { changedNumericFields } from "./numeric-fields";
import { approximateTextWidth, layoutTranslations, preserveSourceIdentity, wrapOverlayText, type MeasureText, type OverlayBlock, type SourceRegion } from "./overlay-layout";
import { mapOCRBlockToSelection, type OCRBlock, type Size } from "./selection";
import type { TranslationDirection } from "./translation";

// A footer often contains a copyright symbol that OCR reads as @ or O.
// Leave its original pixels (including the company name) intact.
const copyright = /^(?:©|@|ⓒ|\(c\)|[oO]|copyright)\s*(?:19|20)\d{2}\b/iu;
const median = (values: number[]) => values.sort((a, b) => a - b)[Math.floor(values.length / 2)]!;

export interface VisionLayout {
  blocks: OverlayBlock[];
  partial: boolean;
  usedDraft: boolean;
}

// Once ink has been covered, never change its mask, font, alignment or DOM
// identity. An ambiguous or overflowing replacement stays in the full text.
export function anchorVision(previous: VisionLayout | null, next: VisionLayout | null,
                             measure: MeasureText = approximateTextWidth): VisionLayout | null {
  if (!previous) return next;
  if (!next) return {...previous, partial:true, usedDraft:true};
  const bySlot = new Map(next.blocks.map(b => [b.indices.join(","), b]));
  const occupied = new Set(previous.blocks.flatMap(b => b.indices));
  let retained = false;
  const blocks = previous.blocks.map(old => {
    const replacement = bySlot.get(old.indices.join(","));
    if (replacement?.text === old.text) return old;
    if (replacement) {
      const width = old.bounds.width - (old.kind === "prose" ? 2 : 0);
      const lines = wrapOverlayText(replacement.text, old.fontSize, width, measure, old.indent);
      if (lines.length * old.lineHeight <= old.height &&
          (old.kind !== "label" || lines.length === old.lines.length) &&
          lines.every((line,i) => measure(line,old.fontSize) <= width - (i ? old.indent : 0))) {
        return {...old, text:replacement.text, lines};
      }
    }
    retained = true;
    return old;
  });
  for (const b of next.blocks) {
    if (!b.indices.some(id => occupied.has(id))) blocks.push(b);
  }
  return {blocks, partial:retained || next.partial, usedDraft:retained || next.usedDraft};
}

export function visionRow(blocks: OCRBlock[], size: Size, text: string,
                          measure: MeasureText = approximateTextWidth, anchored = false): OverlayBlock[] | null {
  if (blocks.length < 2 || blocks.length > 16 || !text) return null;
  const boxes = blocks.map(block => mapOCRBlockToSelection(block, { ...size, x: 0, y: 0 }));
  const mid = median(boxes.map(b => b.y + b.height / 2));
  const height = median(boxes.map(b => b.height));
  // Require one ordered, non-overlapping row. Never guess the correspondence
  // of cells in a table, multiple rows of prose, or reordered OCR results.
  if (boxes.some((b, i) => b.width < 10 || b.height < 10 ||
      Math.abs(b.y + b.height / 2 - mid) > Math.min(b.height, height) * .32 ||
      (i > 0 && boxes[i - 1]!.x + boxes[i - 1]!.width + 2 > b.x))) return null;

  const labels = text.split(/(?:\r?\n|[|｜\t]| +[·•] +| {2,})+/u).map(t => t.trim()).filter(Boolean);
  const last = blocks.length - 1;
  const keepCopyright = copyright.test(blocks[last]!.text.trim());
  if (keepCopyright && labels.length === last && !labels.some(line => /(?:19|20)\d{2}/u.test(line))) {
    labels.push(blocks[last]!.text);
  }
  if (labels.length !== blocks.length) return null;
  const target = Math.max(12, Math.min(18, Math.round(height * .59)));
  const result: OverlayBlock[] = [];
  for (const [index, box] of boxes.entries()) {
    const label = labels[index]!;
    const source = blocks[index]!.text.trim();
    if ((index === last && keepCopyright) || label === source) continue;
    if (changedNumericFields(source, label) || label.length > 60) {
      if (anchored) continue;
      return null;
    }
    let fontSize = target;
    while (fontSize >= 12 && measure(label, fontSize) > box.width - 1) fontSize--;
    if (fontSize < 12) {
      if (anchored) continue;
      return null;
    }
    // Share a baseline, but cover the full ink of each individual OCR box.
    const radius = Math.max(mid - box.y, box.y + box.height - mid, (fontSize + 2) / 2);
    const y = Math.max(0, Math.floor(mid - radius));
    const h = Math.min(size.height, Math.ceil(mid + radius)) - y;
    if (h < fontSize) return null;
    const bounds = { ...box, y, height: h };
    result.push({
      key: "vision-" + index, kind: "label", indices: [index], bounds, sourceBounds: box,
      text: label, lines: [label], fontSize, lineHeight: fontSize + 1, height: h, availableHeight: h,
      indent: 0, truncated: false
    });
  }
  return result.length ? result : null;
}

// Cache hits can arrive before local recognition. Keep all text readable in
// a compact band when exact placement is unavailable. Never modify copy text.
export function compactVisionText(text: string, size: Size, measure: MeasureText = approximateTextWidth): string | null {
  if (size.width < 320 || size.width < 6 * size.height) return null;
  const lines = text.split(/\r?\n/).map(line => line.trim()).filter(Boolean);
  if (lines.length < 2 || lines.length > 16 || lines.some(line => line.length > 48)) return null;
  const row = lines.join("   ·   ");
  return measure(row, 14) <= size.width - 24 ? row : null;
}

// Layout boxes are independent of the translation response. In particular,
// a mail glyph before an address can look like a one-character OCR label.
function besideAddress(box: OCRBlock, boxes: OCRBlock[]) {
  return [...box.text.trim()].length <= 2 && boxes.some(other =>
    other.text.includes("@") && box.x + box.width <= other.x &&
    box.width < other.width * .4 && other.x - box.x - box.width < box.width * 3 &&
    Math.abs(box.y + box.height / 2 - other.y - other.height / 2) < other.height * .6);
}

interface DocumentSlot {
  region: SourceRegion;
  source: string;
  draft: string;
}

function plainLine(line: string) {
  return line.trim().replace(/^#{1,6}\s+/, "").replace(/\*\*(.+?)\*\*/g, "$1")
    .replace(/\[([^\]]+)\]\((?:https?:\/\/|mailto:)[^)]*\)/g, "$1")
    .replace(/^\x60([^\x60]+)\x60$/, "$1").trim();
}

function compatibleFields(source: string, value: string) {
  return !changedNumericFields(source, value) || sameDateFields(source, value);
}

// Anchor unequal sequences on unchanged names, fields and words shared with
// the local draft. Fill only equal-sized gaps; an unmatched line must not
// shift every later paragraph. Unmatched output stays in the full text.
function alignLines(slots: DocumentSlot[], lines: string[]): string[] {
  if (slots.length === lines.length) return lines;
  const count = slots.length, length = lines.length;
  const result = Array<string>(count).fill("");
  if (!length || length > 120) return result;
  const score = slots.map(({source, draft}) => {
    const keys = new Set((source.match(/[A-Za-z][A-Za-z0-9.-]{3,}|\d+:\d+/g) ?? [])
      .filter(s => /[A-Z0-9]/.test(s)));
    const pairs = new Set(Array.from(draft.matchAll(/(?=([\p{Script=Han}]{2}))/gu), m => m[1]!));
    return lines.map(line => {
      if (!compatibleFields(source,line)) return -1;
      let value = 0;
      for (const key of keys) if (line.includes(key)) value += 4;
      for (const pair of pairs) if (line.includes(pair)) value++;
      return value;
    });
  });
  const table = Array.from({length:count+1}, () => new Array<number>(length+1).fill(0));
  for (let i=count-1; i>=0; i--) {
    for (let j=length-1; j>=0; j--) {
      table[i]![j] = Math.max(table[i+1]![j]!, table[i]![j+1]!, table[i+1]![j+1]! + score[i]![j]!);
    }
  }
  let a=0, b=0;
  function fillGap(i: number,j: number) {
    if (i-a === j-b) for (let k=a; k<i; k++) result[k] = lines[b+k-a]!;
    a=i+1;
    b=j+1;
  }
  for (let i=0,j=0; i<count && j<length;) {
    const best = table[i]![j]!;
    if (best === table[i]![j+1]!) {j++; continue;}
    if (best === table[i+1]![j]!) {i++; continue;}
    fillGap(i,j);
    result[i++] = lines[j++]!;
  }
  fillGap(count,length);
  return result;
}

export function visionDocument(blocks: OCRBlock[], regions: SourceRegion[], text: string,
                               direction: TranslationDirection, streaming: boolean,
                               measure: MeasureText = approximateTextWidth,
                               rows: string[] = [], draftOnly = false) {
  const slots: DocumentSlot[] = regions.filter(region =>
    region.indices.length !== 1 || !besideAddress(blocks[region.indices[0]!]!, blocks)
  ).map(region => ({
    region,
    source: region.indices.map(id => blocks[id]!.text).join(" "),
    draft: region.indices.map(id => rows[id]).filter(Boolean).join(" ")
  }));
  if (!slots.length) return null;
  const lines = text.split(/\r?\n/).map(plainLine).filter(Boolean);
  const preserved = new Set(blocks.filter(b => preserveSourceIdentity(b.text)).map(b => b.text.trim()));
  const translated = lines.filter(line => !preserved.has(line) && !(preserved.size && /^\S+@\S+$/.test(line)));
  const physical = !streaming && translated.length !== slots.length && lines.length === blocks.length &&
    !blocks.some((b,i) => preserved.has(b.text.trim()) && lines[i] !== b.text.trim());
  const values = draftOnly ? slots.map(slot => slot.draft) :
    physical ? slots.map(slot => slot.region.indices.map(id => lines[id]!).join(" ")) :
    streaming ? translated : alignLines(slots,translated);
  const output: OverlayBlock[] = [];
  let partial = !physical && !draftOnly && translated.length !== slots.length;
  let usedDraft = false;
  for (const [i, {region,source,draft}] of slots.entries()) {
    if (values[i] === source) continue;
    const render = (value?: string) => {
      if (!value || !compatibleFields(source,value)) return;
      const candidate = layoutTranslations([{...region,indices:[0],rows:undefined}],
        [{ ...blocks[region.indices[0]!]!, text:source }],
        {lines:[value], indexed:{}, hasIndexedEntries:false},direction,measure).blocks[0];
      if (candidate && !candidate.truncated && candidate.fontSize >= 11) return candidate;
    };
    let rendered = render(values[i]);
    if (!rendered) {
      partial = true;
      if (!draftOnly && draft) {
        rendered = render(draft);
        if (rendered) usedDraft = true;
      }
    }
    if (rendered) output.push({...rendered, indices:region.indices});
  }
  return output.length ? {blocks:output, partial, usedDraft} : null;
}

const months = ["january", "february", "march", "april", "may", "june", "july", "august", "september", "october", "november", "december"];
function sameDateFields(source: string, value: string) {
  const english = months.some(month => source.toLowerCase().includes(month) || value.toLowerCase().includes(month));
  if (!english || !/\d\s*月/.test(source + value)) return false;
  const fields = (text: string) => text.replace(/(\d{1,2})[点时](\d{2})分?/g,"$1:$2").replace(/[a-z]+/gi, word => {
    const index = months.indexOf(word.toLowerCase());
    return index < 0 ? word : String(index+1);
  }).match(/\d+(?:[.:]\d+)*/g)?.join(" ");
  return fields(source) === fields(value);
}
