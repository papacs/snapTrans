import type { OCRBlock } from "./selection";
import { changedNumericFields } from "./numeric-fields";

export interface ParsedTranslationOutput {
  hasIndexedEntries: boolean;
  indexed: Record<number, string>;
  lines: string[];
  retained?: Set<number>;
}

export type TranslationDirection = "to-zh" | "to-en" | "to-th";

// detectDirectionForText decides the translation direction based on the
// dominant script in the OCR text: Chinese-dominated text is translated to
// English, otherwise to Chinese.
export function detectDirectionForText(text: string): TranslationDirection {
  const letters = text.match(/\p{L}/gu) ?? [];
  const han = letters.filter(char => /\p{Script=Han}/u.test(char)).length;
  const thai = letters.filter(char => /\p{Script=Thai}/u.test(char)).length;
  const kana = letters.filter(char => /[\p{Script=Katakana}\p{Script=Hiragana}]/u.test(char)).length;
  const hangul = letters.filter(char => /\p{Script=Hangul}/u.test(char)).length;
  if ((kana >= 2 || hangul >= 2) && (kana + hangul) * 8 >= letters.length) return "to-zh";
  return han > thai && han * 100 > letters.length * 35 ? "to-en" : "to-zh";
}

export function parseTranslationOutput(rawText: string, regionCount?: number): ParsedTranslationOutput {
  const indexed: Record<number, string> = {};
  const lines: string[] = [];
  let hasRegionIndices = false;

  for (const rawLine of rawText.split(/\r\n?|\n/)) {
    const cleaned = cleanTranslationLine(rawLine);
    if (!cleaned) {
      continue;
    }

    const indexedLine = parseIndexedLine(cleaned);
    if (regionCount !== undefined && /^(?:\[\d*(?:\]|$)|\d+[.)、:：-](?!\d))/.test(cleaned)) {
      // A partial/empty wire ID must not turn the following row into a
      // positional replacement; unknown IDs cannot enter copy/full text.
      hasRegionIndices = true;
      if (!indexedLine || indexedLine.index > regionCount) continue;
    }
    if (indexedLine) {
      indexed[indexedLine.index] = indexedLine.text;
      lines.push(indexedLine.text);
      continue;
    }

    lines.push(cleaned);
  }

  return {
    hasIndexedEntries: hasRegionIndices || Object.keys(indexed).length > 0,
    indexed,
    lines
  };
}

// Re-evaluate the latest row on each stream update. A partial price can
// become valid on the next token or when a provider repairs a previous ID.
export function parseRegionTranslation(raw: string, blocks: OCRBlock[]): ParsedTranslationOutput {
  const parsed = parseTranslationOutput(raw, blocks.length || undefined);
  if (!blocks.length || (!parsed.hasIndexedEntries && parsed.lines.length !== blocks.length)) return parsed;
  const values = parsed.hasIndexedEntries ? parsed.indexed : parsed.lines;
  for (const key of Object.keys(values)) {
    const index = Number(key) - (parsed.hasIndexedEntries ? 1 : 0);
    const source = blocks[index]?.text;
    if (source && changedNumericFields(source, values[Number(key)]!)) {
      (parsed.retained ??= new Set()).add(index);
      values[Number(key)] = source;
    }
  }
  return parsed;
}

export function translationForOCRBlock(
  blockIndex: number,
  block: OCRBlock,
  parsed: ParsedTranslationOutput,
  blockCount: number,
  direction: TranslationDirection = "to-zh"
): string {
  if (parsed.retained?.has(blockIndex)) return "";
  const candidate = candidateForBlock(blockIndex, parsed, blockCount);
  if (!isTrustedReplacement(block.text, candidate, direction)) {
    return "";
  }
  return candidate;
}

export function isLikelyDuplicateTranslation(leftText: string, rightText: string): boolean {
  const left = normalizeDuplicateText(leftText);
  const right = normalizeDuplicateText(rightText);
  if (left.length < 18 || right.length < 18) {
    return false;
  }

  const leftListIndex = leadingListIndex(leftText);
  const rightListIndex = leadingListIndex(rightText);
  if (leftListIndex && rightListIndex && leftListIndex !== rightListIndex) {
    return false;
  }

  if (left === right) {
    return true;
  }

  const shorter = left.length <= right.length ? left : right;
  const longer = left.length <= right.length ? right : left;
  const lengthRatio = shorter.length / Math.max(1, longer.length);
  if (lengthRatio >= 0.45 && longer.includes(shorter)) {
    return true;
  }

  const prefixLength = commonPrefixLength(left, right);
  const characterSimilarity = setSimilarity(characters(left), characters(right));
  if (prefixLength >= 8 && characterSimilarity >= 0.36) {
    return true;
  }

  return diceSimilarity(ngrams(left, 2), ngrams(right, 2)) >= 0.46;
}

function candidateForBlock(blockIndex: number, parsed: ParsedTranslationOutput, blockCount: number): string {
  if (parsed.hasIndexedEntries) {
    return parsed.indexed[blockIndex + 1] ?? "";
  }

  if (parsed.lines.length === blockCount || blockCount === 1) {
    return parsed.lines[blockIndex] ?? "";
  }

  return "";
}

function cleanTranslationLine(line: string): string {
  let cleaned = line.trim().replace(/^["'“”‘’]+|["'“”‘’]+$/g, "").trim();
  if (!cleaned || cleaned === "```") {
    return "";
  }

  cleaned = cleaned.replace(/\bOCR_TEXT_(BEGIN|END)\b[:：]?\s*/gi, "").trim();
  if (!cleaned || /^(?:[-_*`:]{2,}\s*(?:BEGIN|END)[-_*`:\s]*|(?:BEGIN|END)\s*[-_*`:]{2,})$/i.test(cleaned)) {
    return "";
  }

  if (/^[-_*`:\s]*OCR[-_\s]*TEXT[-_\s]*(BEGIN|END)[-_*`:\s]*$/i.test(cleaned)) {
    return "";
  }

  return cleaned.replace(/^["'“”‘’]+|["'“”‘’]+$/g, "").trim();
}

function parseIndexedLine(line: string): { index: number; text: string } | null {
  const match = line.match(/^(?:\[(\d+)\]|(\d+)[.)、:：-](?!\d))\s*(.*)$/);
  if (!match) {
    return null;
  }

  const index = Number(match[1] ?? match[2]);
  const text = cleanTranslationLine(match[3] ?? "");
  if (!Number.isInteger(index) || index <= 0 || !text) {
    return null;
  }

  return { index, text };
}

function isTrustedReplacement(sourceText: string, translatedText: string, direction: TranslationDirection): boolean {
  const source = normalizeComparableText(sourceText);
  const translated = normalizeComparableText(translatedText);
  if (!source || !translated) {
    return false;
  }

  if (/OCR[-_\s]*TEXT/i.test(translatedText)) {
    return false;
  }

  if (!hasNaturalLanguage(translatedText)) {
    return false;
  }

  if (!isTargetLanguageText(translatedText, direction, sourceText)) {
    return false;
  }

  if (source === translated) {
    return true;
  }

  return true;
}

function normalizeComparableText(text: string): string {
  return text
    .trim()
    .replace(/\s+/g, " ")
    .replace(/^["'“”‘’]+|["'“”‘’]+$/g, "")
    .toLowerCase();
}

function hasNaturalLanguage(text: string): boolean {
  return /[\p{Script=Han}A-Za-zก-ฮ]/u.test(text);
}

function isTargetLanguageText(text: string, direction: TranslationDirection, sourceText: string): boolean {
  if (direction === "to-th") return /[ก-ฮ]/u.test(text);
  const hasHan = /[\p{Script=Han}]/u.test(text);
  const hasLatin = /[A-Za-z]/.test(text);
  if (direction === "to-zh") {
    return hasHan;
  }
  if (!hasLatin || !hasHan) return hasLatin;
  const names = text.match(/[\p{Script=Han}]+/gu) ?? [];
  if (!names.every(name => sourceText.includes(name))) return false;
  // Names may stay in Chinese in an otherwise English sentence. Short
  // greetings/titles need a separate check because "Mr 王小明" has few Latin letters.
  const namePhrase = /^(?:hi|hello|dear|mr\.?|mrs\.?|ms\.?|miss|dr\.?|prof\.?)\s*[,，]?\s*[\p{Script=Han}]{1,6}[\s,，.!！?？:：]*$/iu.test(text.trim());
  const hanCount = Array.from(names.join("")).length;
  const sourceHanCount = sourceText.match(/[\p{Script=Han}]/gu)?.length ?? 0;
  const latinCount = text.match(/[A-Za-z]/g)?.length ?? 0;
  return namePhrase || (latinCount >= hanCount * 2 && sourceHanCount >= hanCount * 2);
}

function normalizeDuplicateText(text: string): string {
  return text
    .trim()
    .toLowerCase()
    .replace(/https?:\/\/\S+/g, "")
    .replace(/[^\p{Script=Han}\p{Script=Thai}a-z0-9]+/gu, "");
}

function leadingListIndex(text: string): string | null {
  const match = text.trim().match(/^(\d+)[.)、．]\s+/);
  return match?.[1] ?? null;
}

function commonPrefixLength(left: string, right: string): number {
  const limit = Math.min(left.length, right.length);
  let index = 0;
  while (index < limit && left[index] === right[index]) {
    index += 1;
  }
  return index;
}

function characters(text: string): string[] {
  return Array.from(text);
}

function ngrams(text: string, size: number): string[] {
  const chars = characters(text);
  if (chars.length <= size) {
    return chars.length > 0 ? [chars.join("")] : [];
  }

  const result: string[] = [];
  for (let index = 0; index <= chars.length - size; index += 1) {
    result.push(chars.slice(index, index + size).join(""));
  }
  return result;
}

function setSimilarity(leftItems: string[], rightItems: string[]): number {
  const left = new Set(leftItems);
  const right = new Set(rightItems);
  if (left.size === 0 || right.size === 0) {
    return 0;
  }

  let intersection = 0;
  for (const item of left) {
    if (right.has(item)) {
      intersection += 1;
    }
  }
  return intersection / Math.min(left.size, right.size);
}

function diceSimilarity(leftItems: string[], rightItems: string[]): number {
  const left = new Set(leftItems);
  const right = new Set(rightItems);
  if (left.size === 0 || right.size === 0) {
    return 0;
  }

  let intersection = 0;
  for (const item of left) {
    if (right.has(item)) {
      intersection += 1;
    }
  }
  return (2 * intersection) / (left.size + right.size);
}
