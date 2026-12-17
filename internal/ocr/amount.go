package ocr

import (
	"regexp"
	"slices"
	"strings"
)

// Never infer a missing digit from the shape of an OCR error. Only accept
// a second reading that differs in the malformed final character alone.
var brokenFraction = regexp.MustCompile(`[0-9]+[.,][0-9][(OoIl|]$`)
var brokenPrice = regexp.MustCompile(`(?:\p{Sc}|\b(?:USD|EUR|GBP|CNY|RMB|JPY|HKD|THB|AUD|CAD|SGD))\s*[+-]?[0-9][0-9,]*\.[0-9][Ss]$`)

func suspectFraction(b Block) bool {
	// A trailing S can be a unit (e.g. seconds). Require a currency marker.
	return b.Confidence < .97 && (brokenFraction.MatchString(b.Text) || brokenPrice.MatchString(b.Text))
}

func verifyFractions(first, second Result) Result {
	blocks := slices.Clone(first.Blocks)
	for i, old := range blocks {
		if !suspectFraction(old) {
			continue
		}
		prefix := compactText(old.Text)
		for _, b := range second.Blocks {
			if b.Confidence < max(.92, old.Confidence) || b.Confidence > 1 || blockOverlapRatio(old, b) < .85 ||
				b.Width < .85*old.Width || b.Width > 1.15*old.Width {
				continue
			}
			suffix, ok := strings.CutPrefix(compactText(b.Text), prefix[:len(prefix)-1])
			if ok && len(suffix) == 1 && suffix[0] >= '0' && suffix[0] <= '9' {
				blocks[i].Text, blocks[i].Confidence = b.Text, b.Confidence
				break
			}
		}
	}
	return resultFromBlocks(blocks)
}

var suspectCurrency = regexp.MustCompile(`\b([0-9][A-Z]{2}|[A-Z][0-9][A-Z]|[A-Z]{2}[0-9])\s+[+-]?[0-9][0-9,]*\.[0-9]{2}$`)
var currencyCode = regexp.MustCompile(`\b(USD|EUR|GBP|CNY|RMB|JPY|HKD|THB|AUD|CAD|SGD)\s+`)

// Require a real code in the original-pixel read, plus an identical label,
// sign and amount. Product codes elsewhere in the line are left alone.
func sameAmountWithCurrency(before, after string) bool {
	old := suspectCurrency.FindStringSubmatchIndex(before)
	if old == nil {
		return false
	}
	code := before[old[2]:old[3]]
	for _, loc := range currencyCode.FindAllStringSubmatchIndex(after, -1) {
		alt := after[loc[2]:loc[3]]
		if oneLetterEdit([]rune(code), []rune(alt)) &&
			compactText(before[:old[2]]+alt+before[old[3]:]) == compactText(after) {
			return true
		}
	}
	return false
}
