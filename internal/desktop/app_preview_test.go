package desktop

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"snaptrans/internal/config"
	"snaptrans/internal/translator"
)

type fakePreview func(context.Context, string, []string) []string

func (f fakePreview) Translate(ctx context.Context, lang string, lines []string) []string {
	return f(ctx, lang, lines)
}

func TestPreviewRespectsProviderSpeedAndInstructions(t *testing.T) {
	cfg := config.Default()
	cfg.Provider, cfg.FastTranslation = "codex", true
	a := &App{}
	require.False(t, a.canPreview(cfg, translator.DirectionAuto))
	a.preview = fakePreview(func(context.Context, string, []string) []string { return nil })
	require.True(t, a.canPreview(cfg, translator.DirectionAuto))
	require.False(t, a.canPreview(cfg, translator.Direction("to-th")))
	for _, change := range []func(*config.Config){
		func(c *config.Config) { c.Provider = "deepseek" },
		func(c *config.Config) { c.FastTranslation = false },
		func(c *config.Config) { c.SystemPrompt = "custom" },
		func(c *config.Config) { c.Glossary = "name=术语" },
	} {
		other := cfg
		change(&other)
		require.False(t, a.canPreview(other, translator.DirectionToChinese))
	}
}

func draftText(ctx context.Context, worker previewTranslator, text string, direction translator.Direction) string {
	draft, _ := localDraft(ctx, worker, text, direction)
	return draft
}

func TestDraftChecksDirectionCompletenessAndNumbers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	worker := fakePreview(func(_ context.Context, d string, lines []string) []string {
		calls++
		if d == "to-en" {
			return []string{"Meeting tomorrow morning."}
		}
		require.Equal(t, "to-zh", d)
		return []string{"请在 15:30 之前回复。", "明天开会。"}
	})
	const source = "Please reply by 15:30.\nMeeting tomorrow."
	require.Equal(t, "请在 15:30 之前回复。\n明天开会。", draftText(ctx, worker, source, translator.DirectionAuto))
	require.Equal(t, "Meeting tomorrow morning.", draftText(ctx, worker, "明天上午开会。", translator.DirectionAuto))
	require.Empty(t, draftText(ctx, worker, strings.Replace(source, "15:30", "16:30", 1), translator.DirectionAuto))
	require.Empty(t, draftText(ctx, worker, "Please reply by 15:30.", translator.DirectionAuto))
	for _, s := range []string{"", "12345", "こんにちは", "Привет", "สวัสดี", strings.Repeat("word", 70), strings.Repeat("line\n", 11)} {
		require.Empty(t, draftText(ctx, worker, s, translator.DirectionAuto))
	}
	require.Empty(t, draftText(ctx, worker, source, translator.DirectionToEnglish))
	cancel()
	require.Empty(t, draftText(ctx, worker, source, translator.DirectionAuto))
	require.Equal(t, 4, calls)
}

func TestLateOrUnavailablePreviewIsDiscarded(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	require.Empty(t, draftText(ctx, fakePreview(func(context.Context, string, []string) []string { return nil }), "Short example.", translator.DirectionAuto))
	worker := fakePreview(func(context.Context, string, []string) []string { cancel(); return []string{"已取消的译文"} })
	require.Empty(t, draftText(ctx, worker, "Short example.", translator.DirectionAuto))
}
