import type { HistoryEntry } from "../services/backend";
import type { SettingsLocale } from "../i18n/settings";
import { changedNumericFields } from "./numeric-fields";

// Only strip our bracketed wire indices; preserve ordinary numbered lists.
export function readableTranslation(text: string, source = ""): string {
  const originals = source.split(/\r?\n/).map(line => line.trim()).filter(Boolean);
  const checked = (value: string, i: number) => {
    const original = originals[i];
    return original && changedNumericFields(original, value) ? original : value;
  };
  const entries = new Map<number, string>();
  let current: number | null = null;
  for (const line of text.trim().split("\n")) {
    const match = line.match(/^\s*\[(\d+)\]\s*(.*)$/);
    if (match) { current = Number(match[1]); entries.set(current, match[2]!); }
    else if (current !== null) entries.set(current, entries.get(current) + "\n" + line);
    else if (line.trim()) {
      const lines = text.trim().split(/\r?\n/);
      return lines.length === originals.length ? lines.map(checked).join("\n") : text.trim();
    }
  }
  return entries.size ? [...entries].sort(([a], [b]) => a - b).map(([id, value]) => checked(value.trim(), id - 1)).join("\n") : text.trim();
}

export function bilingualHistoryText(entry: HistoryEntry, locale: SettingsLocale): string {
  const labels = locale === "en" ? ["Original", "Translation"] : ["原文", "译文"];
  const translated = readableTranslation(entry.translation, entry.kind === "learning" ? "" : entry.source);
  return labels[0] + "：\n" + entry.source.trim() + "\n\n" + labels[1] + "：\n" + translated;
}

export function historyTimestamp(timestamp: string, locale: SettingsLocale): string {
  const date = new Date(timestamp);
  if (!Number.isFinite(date.getTime())) return locale === "en" ? "Unknown time" : "时间未知";
  return new Intl.DateTimeFormat(locale, {year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", second: "2-digit", hourCycle: "h23"}).format(date);
}
