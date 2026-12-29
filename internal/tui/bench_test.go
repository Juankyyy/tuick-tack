package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"tuick-tack/internal/config"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/stats"
)

func BenchmarkViewIdle(b *testing.B) {
	m, _ := testModel(120, 40)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.View()
	}
}

func BenchmarkViewRunning(b *testing.B) {
	m, _ := testModel(120, 40)
	applyRunning(m)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.View()
	}
}

func BenchmarkViewCelebration(b *testing.B) {
	m, _ := testModel(120, 40)
	applyRunning(m)
	m.applyState(protocol.StateMessage{
		Type: protocol.TypeState, Status: "finished",
		DurationMS: 300000, Label: "5 min", FinishSeq: 1,
	})
	for i := 0; i < 20; i++ {
		if m.confetti != nil {
			m.confetti.Update(0.033)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.View()
	}
}

func BenchmarkViewBySize(b *testing.B) {
	for _, size := range [][2]int{{48, 22}, {80, 24}, {120, 40}} {
		for _, background := range []string{config.BackgroundAcrylic, config.BackgroundAuroraVeil} {
			for _, running := range []bool{false, true} {
				state := "idle"
				if running {
					state = "running"
				}
				name := fmt.Sprintf("%dx%d/%s/%s", size[0], size[1], background, state)
				b.Run(name, func(b *testing.B) {
					m, _ := testModel(size[0], size[1])
					cfg := config.Default()
					cfg.Background = background
					m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.NewConfigPayload(cfg)})
					if running {
						applyRunning(m)
					}
					b.ReportAllocs()
					for b.Loop() {
						_ = m.View()
					}
				})
			}
		}
	}
}

func BenchmarkStatistics(b *testing.B) {
	for _, count := range []int{0, stats.Cap} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			m, clock := testModel(120, 40)
			now := clock.Now()
			path := filepath.Join(b.TempDir(), "history.jsonl")
			file, err := os.Create(path)
			if err != nil {
				b.Fatal(err)
			}
			enc := json.NewEncoder(file)
			for i := range count {
				record := stats.Record{
					StartedMS: now.Add(time.Duration(i-count) * time.Hour).UnixMilli(),
					PlannedMS: 25 * 60_000,
					ElapsedMS: 25 * 60_000,
					Label:     fmt.Sprintf("Preset %d", i%8+1),
					Outcome:   stats.Completed,
				}
				if err := enc.Encode(record); err != nil {
					_ = file.Close()
					b.Fatal(err)
				}
			}
			if err := file.Close(); err != nil {
				b.Fatal(err)
			}

			store := stats.NewStore(path)
			if skipped, err := store.Load(); err != nil || skipped != 0 {
				b.Fatalf("load history: skipped %d, error %v", skipped, err)
			}
			if got := len(store.Records()); got != count {
				b.Fatalf("got %d history records, want %d", got, count)
			}
			b.Run("load", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, err := store.Load(); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("aggregate", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_ = store.Aggregate(now, now.Location())
				}
			})

			m.openStats()
			m.handleServerEvent(serverEventMsg{msg: protocol.NewStats(store.Aggregate(now, now.Location()))})
			for _, tab := range []struct {
				name  string
				index int
			}{{"overview", statsTabOverview}, {"sessions", statsTabRecent}} {
				b.Run(tab.name, func(b *testing.B) {
					m.setStatsTab(tab.index)
					b.ReportAllocs()
					for b.Loop() {
						_ = m.View()
					}
				})
			}
		})
	}
}
