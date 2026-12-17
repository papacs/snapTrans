// Compare strings, never floating point values. Keep leading zeros, signs,
// fractional precision and the letters of an invoice or tracking code.
function normalizeFields(text: string): string {
  return text.normalize("NFKC").trim()
    .replace(/−/g, "-")
    .replace(/(\d{4})年\s*(\d{1,2})月\s*(\d{1,2})日/g, "$1-$2-$3")
    .replace(/(\d{4})\/(\d{1,2})\/(\d{1,2})/g, "$1-$2-$3")
    .replace(/(\d),(?=\d{3}(?:\D|$))/g, "$1")
    .replace(/(\p{Sc})\s+(?=[+-]?\d)/gu, "$1");
}

export function standaloneField(text: string): boolean {
  return isStandalone(normalizeFields(text));
}

function isStandalone(value: string): boolean {
  return /^[\p{Sc}%]$/u.test(value) || /^(?:[+-]?\p{Sc}|(?:USD|EUR|CNY|RMB|THB|JPY|GBP|HKD|AUD|CAD|SGD)\s*)?[+-]?\d+(?:[-./:,]\d+)*(?:\s*(?:%|USD|EUR|CNY|RMB|THB|JPY|GBP|HKD|AUD|CAD|SGD|AM|PM))?$/iu.test(value) ||
    /^(?=.*\d{3})#?[A-Za-z0-9]+(?:[-_/][A-Za-z0-9]+)*$/.test(value);
}

const fieldTokens = /\b[A-Za-z]+[-_/]?\d{3,}(?:[-_/][A-Za-z0-9]+)*[A-Za-z]*|[+-]?\p{Sc}?[+-]?\d+(?:[.,:/-]\d+)*%?|\b(?:USD|EUR|CNY|RMB|THB|JPY|GBP|HKD|AUD|CAD|SGD|AM|PM)\b/gu;

export function changedNumericFields(source: string, candidate: string): boolean {
  if (!/[0-9０-９]/.test(source)) return false;
  const original = normalizeFields(source);
  if (isStandalone(original)) return original !== normalizeFields(candidate);
  // Avoid suppressing natural translations of list markers or short counts.
  if (!/\d{4}|\d[.,:]\d|\d+[-/]\d+[-/]\d+|\p{Sc}\s*[+-]?\d|\d+%|[A-Za-z#][-_/]?\d{3}|\b(?:USD|EUR|CNY|RMB|THB|JPY|GBP|HKD|AUD|CAD|SGD|ID)\b|编号|订单号/u.test(original)) return false;
  const tokens = (value: string) => value.match(fieldTokens)?.join("\n");
  return tokens(original) !== tokens(normalizeFields(candidate));
}
