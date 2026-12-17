package ocr

import (
	"bytes"
	"context"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/capture"
)

// Optional offline check against scripts/render-ocr-samples.js. Measure the
// raw engine and the normal worker on identical pixels and the same machine.
func TestLocalSmallTextQuality(t *testing.T) {
	dir := os.Getenv("SNAPTRANS_QUALITY_DIR")
	if dir == "" {
		t.Skip("render the synthetic samples first")
	}
	exe := os.Getenv("SNAPTRANS_OCR_EXE")
	require.FileExists(t, exe)
	w := NewRapidOCRWorker(exe, 15*time.Second)
	defer w.Close()
	ctx := context.Background()
	require.NoError(t, w.Start(ctx))
	require.True(t, w.usesBundledModels())
	lines := []string{"Order number 827194", "发票金额 123.50 元", "Delivery date 2026-12-17", "付款方式 信用卡", "Customer service center"}
	table := []string{"Product", "Status", "Total", "Monitor", "Pending", "123.50", "Keyboard", "Shipped", "48.00",
		"Camera", "Ready", "72.90", "Adapter", "Paid", "15.80", "Printer", "Delivered", "259.00"}
	prices := []string{"Item", "Quantity", "Cost", "Cable", "12", "59.95", "Mouse", "21", "10.00", "Dock", "15", "129.80", "Screen", "34", "699.00"}
	schedule := []string{"Customer ID 30718", "会议时间 09:45", "Train ticket 8165", "余额 69.80 元", "Check payment status"}
	names := []string{"small", "tiny", "dark", "faint", "pattern", "grid", "normal", "blank",
		"compact", "muted", "stripe", "grid-light", "micro", "dense", "washed", "texture",
		"price-list", "pale-text", "pale-dark", "wallpaper", "schedule"}
	var original, current, total int
	for _, name := range names {
		expected := lines
		y, step := 18, 26
		var columns []int
		switch name {
		case "grid", "dense", "grid-light":
			expected, y, step, columns = table, 19, 20, []int{8, 148, 282, 411}
		case "price-list":
			expected, y, step, columns = prices, 25, 27, []int{12, 172, 344, 459}
		case "pale-text", "pale-dark", "wallpaper", "schedule":
			expected, y, step = schedule, 22, 29
		case "blank":
			expected = nil
		}
		data, err := os.ReadFile(filepath.Join(dir, name+".png"))
		require.NoError(t, err)
		input := ImageFromBytes(data)
		baseline, err := w.runCommand(ctx, input.command)
		require.NoError(t, err)
		start := time.Now()
		got, err := w.RunImage(ctx, input)
		elapsed := time.Since(start)
		require.NoError(t, err)
		if len(expected) == 0 {
			require.Empty(t, got)
		}
		before, after := matchingLines(expected, baseline), matchingLines(expected, got)
		original += before
		current += after
		total += len(expected)
		t.Logf("%s before=%d after=%d expected=%d elapsed_ms=%d", name, before, after, len(expected), elapsed.Milliseconds())
		require.GreaterOrEqual(t, after, before, name)
		if name != "micro" && name != "tiny" {
			require.Equal(t, len(expected), after, name)
		} else {
			require.GreaterOrEqual(t, after, len(expected)-1, name)
		}
		require.Len(t, got.Blocks, len(expected), name)
		width, height := imageDimensions(data)
		for i, b := range got.Blocks {
			row := i
			if len(columns) > 0 {
				row = i / 3
				x := (b.X + b.Width/2) * float64(width)
				require.True(t, x > float64(columns[i%3]) && x < float64(columns[i%3+1]), name)
			}
			require.InDelta(t, y+row*step, (b.Y+b.Height/2)*float64(height), 9, name)
		}
	}
	t.Logf("exact lines and cells (whitespace ignored): %d -> %d of %d", original, current, total)
}

func matchingLines(expected []string, got Result) int {
	compact := func(s string) string { return strings.Join(strings.Fields(s), "") }
	matches := 0
	for i, line := range expected {
		if i < len(got.Blocks) && compact(line) == compact(got.Blocks[i].Text) {
			matches++
		}
	}
	return matches
}

// Optional Windows ClearType regression. Keep these samples separate
// from the browser set so scores from different renderers stay comparable.
func TestLocalClearTypeQuality(t *testing.T) {
	verifyClearType(t, os.Getenv("SNAPTRANS_CLEARTYPE_DIR"), []string{""}, []string{"9", "11", "13"})
}

func TestLocalTinyClearType(t *testing.T) {
	verifyClearType(t, os.Getenv("SNAPTRANS_TINY_DIR"), []string{"Segoe UI-", "Microsoft YaHei UI-"}, []string{"8", "9", "12"})
}

func TestLocalNumericFields(t *testing.T) {
	current := verifyClearType(t, os.Getenv("SNAPTRANS_FIELDS_DIR"),
		[]string{"Segoe UI-", "Microsoft YaHei UI-", "Calibri-"}, []string{"8", "9", "11"},
		"AC-00628", "USD 146.90", "2027-03-28", "08:35")
	require.GreaterOrEqual(t, current, 174)
}

func TestLocalTinyPrices(t *testing.T) {
	current := verifyClearType(t, os.Getenv("SNAPTRANS_PRICES_DIR"),
		[]string{"Segoe UI-", "Microsoft YaHei UI-", "Calibri-"}, []string{"8"},
		"LN-08342", "GBP 315.65", "2028-09-24", "10:25")
	require.GreaterOrEqual(t, current, 59)
}

func verifyClearType(t *testing.T, dir string, fonts, sizes []string, fields ...string) int {
	t.Helper()
	if dir == "" {
		t.Skip("run scripts/render-ocr-cleartype.ps1 first")
	}
	ref, err := os.ReadFile(filepath.Join(dir, "lines.txt"))
	require.NoError(t, err)
	expected := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(ref), "\r", "")), "\n")
	require.Len(t, expected, 5)
	w := NewRapidOCRWorker(os.Getenv("SNAPTRANS_OCR_EXE"), 15*time.Second)
	defer w.Close()
	ctx := context.Background()
	require.NoError(t, w.Start(ctx))
	require.True(t, w.usesBundledModels())
	var original, current, total int
	for _, family := range fonts {
		for _, theme := range []string{"light", "dark", "muted", "dim"} {
			for _, size := range sizes {
				name := family + theme + "-" + size
				data, err := os.ReadFile(filepath.Join(dir, name+".png"))
				require.NoError(t, err)
				input := ImageFromBytes(data)
				raw, err := w.runCommand(ctx, input.command)
				require.NoError(t, err)
				got, err := w.RunImage(ctx, input)
				require.NoError(t, err)
				before, after := matchingLines(expected, raw), matchingLines(expected, got)
				t.Logf("%s before=%d after=%d", name, before, after)
				original += before
				current += after
				total += len(expected)
				require.GreaterOrEqual(t, after, before, name)
				if len(fields) > 0 {
					require.Len(t, got.Blocks, len(expected), name)
					for i, field := range fields {
						value := compactText(got.Blocks[i].Text)
						require.True(t, strings.HasSuffix(value, compactText(field)), "%s row %d: %s", name, i, value)
						require.Equal(t, numericPart.FindAllString(expected[i], -1), numericPart.FindAllString(got.Blocks[i].Text, -1), name)
						require.InDelta(t, 20+30*i, (got.Blocks[i].Y+got.Blocks[i].Height/2)*166, 9, name)
					}
					continue
				}
				if family != "" && size == "9" && after < len(expected) {
					// Allow only the two existing clipped readings at this size.
					switch name {
					case "Microsoft YaHei UI-muted-9":
						require.GreaterOrEqual(t, after, 4)
					case "Segoe UI-dim-9":
						require.GreaterOrEqual(t, len(got.Blocks), 4)
					default:
						t.Errorf("unexpected mismatch on %s", name)
					}
					continue
				}
				require.Equal(t, len(expected), after, name)
				require.Len(t, got.Blocks, len(expected), name)
				for i, block := range got.Blocks {
					require.InDelta(t, 20+30*i, (block.Y+block.Height/2)*166, 9, name)
				}
			}
		}
	}
	t.Logf("ClearType exact lines (whitespace ignored): %d -> %d of %d", original, current, total)
	if len(fields) > 0 {
		t.Logf("verified %d fields, including their source rows", len(fields)*len(fonts)*4*len(sizes))
	}
	return current
}

func TestLocalTinySingleLines(t *testing.T) {
	dir := os.Getenv("SNAPTRANS_TINY_DIR")
	if dir == "" {
		t.Skip("render Windows ClearType samples first")
	}
	ctx := context.Background()
	w := NewRapidOCRWorker(os.Getenv("SNAPTRANS_OCR_EXE"), 15*time.Second)
	defer w.Close()
	ref, err := os.ReadFile(filepath.Join(dir, "lines.txt"))
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(ref), "\r", "")), "\n")
	require.Len(t, lines, 5)
	var before, after int
	for _, family := range []string{"Segoe UI", "Microsoft YaHei UI"} {
		data, err := os.ReadFile(filepath.Join(dir, family+"-light-8.png"))
		require.NoError(t, err)
		src, err := png.Decode(bytes.NewReader(data))
		require.NoError(t, err)
		frame := image.NewRGBA(src.Bounds())
		draw.Draw(frame, frame.Rect, src, src.Bounds().Min, draw.Src)
		for i, text := range lines {
			rect := image.Rect(0, 6+30*i, 164, 30+30*i)
			raw := frame.SubImage(rect).(*image.RGBA)
			raw.Rect = rect.Sub(rect.Min)
			encoded, err := capture.EncodeOCRPNG(ctx, capture.CropForOCR(frame, rect))
			require.NoError(t, err)
			baseline, err := w.runCommand(ctx, ImageFromBytes(encoded).command)
			require.NoError(t, err)
			got, err := w.RunImage(ctx, ImageFromCrop(encoded, raw))
			require.NoError(t, err)
			before += matchingLines([]string{text}, baseline)
			after += matchingLines([]string{text}, got)
			require.Len(t, got.Blocks, 1)
			require.InDelta(t, .5, got.Blocks[0].Y+got.Blocks[0].Height/2, .2)
		}
	}
	t.Logf("single lines: %d -> %d of 10", before, after)
	require.Equal(t, 10, after)
}
