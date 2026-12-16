package ocr

import (
	"context"
	"math"
	"strings"
	"unicode"
)

func (w *Worker) startPair(ctx context.Context, start func(*Worker, context.Context) error) error {
	_, err := w.runPair(ctx, func(engine *Worker, ctx context.Context) (Result, error) {
		return Result{}, start(engine, ctx)
	})
	return err
}

// Both engines share a deadline. Drain both responses before returning so a
// cancelled request cannot leave one engine busy on the next selection.
func (w *Worker) runPair(parent context.Context, run func(*Worker, context.Context) (Result, error)) (Result, error) {
	if err := parent.Err(); err != nil {
		return Result{}, err
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	type response struct {
		index  int
		result Result
		err    error
	}
	completed := make(chan response, 2)
	for i, engine := range w.pair {
		go func(i int, engine *Worker) {
			result, err := run(engine, ctx)
			completed <- response{i, result, err}
		}(i, engine)
	}
	var results [2]Result
	var firstErr error
	for range w.pair {
		resp := <-completed
		if resp.err != nil && firstErr == nil {
			firstErr = resp.err
			cancel()
		}
		results[resp.index] = resp.result
	}
	if err := parent.Err(); err != nil {
		return Result{}, err
	}
	if firstErr != nil {
		return Result{}, firstErr
	}
	return mergeRecognitions(results[0], results[1]), nil
}

// Both profiles use the same detector. Match by position, never ordinal:
// one recognizer can omit an entire line. Prefer the default engine for Latin
// text, IDs and numbers. Only confident Thai words can replace a reading.
func mergeRecognitions(base, thai Result) Result {
	if len(thai.Blocks) == 0 {
		return base
	}
	blocks := append([]Block(nil), base.Blocks...)
	for _, candidate := range thai.Blocks {
		if candidate.Confidence < 0.75 || strings.IndexFunc(candidate.Text, func(r rune) bool { return r >= 'ก' && r <= 'ฮ' }) < 0 {
			continue
		}
		best, overlap := -1, 0.0
		for i, b := range blocks {
			if ratio := blockOverlapRatio(b, candidate); ratio > overlap {
				best, overlap = i, ratio
			}
		}
		if overlap < 0.2 {
			if candidate.Confidence >= 0.85 {
				blocks = append(blocks, candidate)
			}
			continue
		}
		b := blocks[best]
		a1, a2 := b.Width*b.Height, candidate.Width*candidate.Height
		if overlap < 0.75 || math.Min(a1, a2) < 0.75*math.Max(a1, a2) || b.Confidence == 0 {
			continue
		}
		margin := 0.03
		if strings.ContainsFunc(b.Text, func(r rune) bool { return unicode.In(r, unicode.Han) }) && b.Confidence >= 0.85 {
			margin = 0.12
		}
		if candidate.Confidence >= b.Confidence+margin {
			blocks[best].Text = candidate.Text
			blocks[best].Confidence = candidate.Confidence
		}
	}
	sortBlocks(blocks)
	lines := make([]string, 0, len(blocks))
	for _, b := range blocks {
		appendPart(&lines, b.Text)
	}
	if len(lines) == 0 {
		return base
	}
	return Result{Text: strings.Join(lines, "\n"), Blocks: blocks}
}
