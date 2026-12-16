package translator

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"sync"
	"time"
)

// A bounded, process-local memo for successful translations only. Keys are
// hashes: screenshots, source text and credentials are never retained here.
// Replies and other generative actions deliberately bypass it.
var recentTranslations translationMemo

type freshTranslationKey struct{}

// WithFreshTranslation asks for a new model response for this request only.
// A failed refresh leaves the last successful answer intact.
func WithFreshTranslation(ctx context.Context) context.Context {
	return context.WithValue(ctx, freshTranslationKey{}, true)
}

func IsFreshTranslation(ctx context.Context) bool {
	return ctx.Value(freshTranslationKey{}) == true
}

func cachedTranslation(ctx context.Context, key [32]byte) (memoEntry, bool) {
	if IsFreshTranslation(ctx) {
		return memoEntry{}, false
	}
	return recentTranslations.get(key, time.Now())
}

type memoEntry struct {
	key       [32]byte
	text      string
	direction Direction
	expires   time.Time
}

type translationMemo struct {
	sync.Mutex
	entries [16]memoEntry
	next    int
}

func translationMemoKey(options Options, mode, input string, direction Direction) [32]byte {
	raw, _ := json.Marshal(struct {
		Options     Options
		Mode, Input string
		Direction   Direction
	}{options, mode, input, direction})
	return sha256.Sum256(raw)
}

func (m *translationMemo) get(key [32]byte, now time.Time) (memoEntry, bool) {
	m.Lock()
	defer m.Unlock()
	for i, entry := range m.entries {
		if entry.text != "" && !now.Before(entry.expires) {
			m.entries[i] = memoEntry{}
			continue
		}
		if entry.text != "" && entry.key == key {
			return entry, true
		}
	}
	return memoEntry{}, false
}

func (m *translationMemo) put(key [32]byte, text string, direction Direction, now time.Time) {
	if text == "" || len(text) > 64<<10 {
		return
	}
	m.Lock()
	defer m.Unlock()
	entry := memoEntry{key: key, text: text, direction: direction, expires: now.Add(10 * time.Minute)}
	for i, old := range m.entries {
		if old.text != "" && old.key == key {
			m.entries[i] = entry
			return
		}
	}
	m.entries[m.next] = entry
	m.next = (m.next + 1) % len(m.entries)
}
