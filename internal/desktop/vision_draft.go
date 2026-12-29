package desktop

import (
	"context"
	"image"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"snaptrans/internal/ocr"
	"snaptrans/internal/translator"
)

// Rows retain their original OCR indices. An empty slot means "leave the
// original visible", never "shift the next translation into this position".
type visionDraftPayload struct {
	Generation int      `json:"generation"`
	Direction  string   `json:"direction"`
	Rows       []string `json:"rows"`
}

type draftParagraph struct {
	first int
	text  string
}

func draftParagraphs(blocks []ocr.Block, size image.Point) []draftParagraph {
	var paragraphs []draftParagraph
	for i, b := range blocks {
		text := strings.TrimSpace(b.Text)
		if i > 0 {
			prev := blocks[i-1]
			p := &paragraphs[len(paragraphs)-1]
			gap := b.Y - prev.Y - prev.Height
			h := math.Min(prev.Height, b.Height)
			// Only join obvious wrapped lines in the same column. Avoid lists,
			// adjacent controls, addresses and isolated headings.
			if h > 0 && math.Abs(prev.X-b.X) <= math.Max(4/float64(size.X), .30*h*float64(size.Y)/float64(size.X)) &&
				gap >= -.30*h && gap <= .38*math.Max(b.Height, prev.Height) &&
				math.Max(b.Height, prev.Height) < 1.35*h && prev.Width > .40 &&
				utf8.RuneCountInString(prev.Text) >= 30 && !strings.ContainsAny(prev.Text+text, "@") &&
				!strings.ContainsRune(".!?。！？:：;；", lastRune(strings.TrimSpace(prev.Text))) &&
				utf8.RuneCountInString(p.text)+utf8.RuneCountInString(text) < 240 {
				p.text += " " + text
				continue
			}
		}
		paragraphs = append(paragraphs, draftParagraph{first: i, text: text})
	}
	return paragraphs
}

func lastRune(s string) rune {
	r, _ := utf8.DecodeLastRuneInString(s)
	return r
}

func previewableParagraph(s string) bool {
	if strings.Contains(s, "@") || strings.Contains(s, "://") || utf8.RuneCountInString(s) > 240 {
		return false
	}
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			if !unicode.In(r, unicode.Latin, unicode.Han) {
				return false
			}
			letters++
		}
	}
	return letters > 1
}

// Smaller batches get the first complete paragraphs on screen before the
// whole document is decoded. One bad row never vetoes unrelated paragraphs.
func streamVisionDraft(ctx context.Context, worker previewTranslator, result ocr.Result, size image.Point, direction translator.Direction, publish func([]string)) {
	source := translator.DetectDirection(result.Text)
	if direction != translator.DirectionAuto && direction != source {
		return
	}
	paragraphs := draftParagraphs(result.Blocks, size)
	rows := make([]string, len(result.Blocks))
	for len(paragraphs) > 0 && ctx.Err() == nil {
		var inputs []string
		var indices []int
		limit := 4
		if len(paragraphs) > 2 && paragraphs[0].first == 0 {
			limit = 2
			if utf8.RuneCountInString(paragraphs[0].text) >= 80 {
				limit = 1
			}
		}
		for len(paragraphs) > 0 && len(inputs) < limit {
			p := paragraphs[0]
			paragraphs = paragraphs[1:]
			if !previewableParagraph(p.text) {
				continue
			}
			indices = append(indices, p.first)
			inputs = append(inputs, p.text)
		}
		if len(inputs) == 0 {
			return
		}
		out := worker.Translate(ctx, string(source), inputs)
		if ctx.Err() != nil || len(out) != len(inputs) {
			return
		}
		updated := false
		for i, s := range out {
			s = strings.TrimSpace(s)
			if s == "" || s == inputs[i] || strings.ContainsAny(s, "\r\n") {
				continue
			}
			rows[indices[i]] = s
			updated = true
		}
		if updated {
			publish(append([]string(nil), rows...))
		}
	}
}

func (a *App) previewVision(parent context.Context, result ocr.Result, size image.Point, direction translator.Direction, generation int, started time.Time, ocrTime time.Duration) {
	if len(result.Blocks) < 3 || len(result.Blocks) > 96 || size.X > size.Y*6 {
		a.previewText(parent, result.Text, direction, generation, started, ocrTime)
		return
	}
	ctx, cancel := context.WithDeadline(parent, started.Add(8*time.Second))
	defer cancel()
	a.draftBand(ctx, result, size, direction, generation, started, ocrTime, nil)
}

func (a *App) draftBand(ctx context.Context, result ocr.Result, size image.Point, direction translator.Direction, generation int, started time.Time, ocrTime time.Duration, prefix []string) []string {
	last := make([]string, len(result.Blocks))
	resolved := translator.DetectDirection(result.Text)
	first := true
	streamVisionDraft(ctx, a.preview, result, size, direction, func(rows []string) {
		if ctx.Err() != nil {
			return
		}
		if first && a.log != nil {
			a.log.Infof("generation=%d local_preview_ms=%d preview_ocr_ms=%d document_blocks=%d row_offset=%d", generation, time.Since(started).Milliseconds(), ocrTime.Milliseconds(), len(rows), len(prefix))
		}
		first = false
		last = rows
		values := append(prefix[:len(prefix):len(prefix)], rows...)
		runtime.EventsEmit(a.ctx, "translation-preview", visionDraftPayload{Generation: generation, Direction: string(resolved), Rows: values})
	})
	return last
}
