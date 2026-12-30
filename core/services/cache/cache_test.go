package cache

import (
	"context"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/diagnoxix/core/utils"
	"go.uber.org/zap"
)

func TestNewAICacheFallsBackForInvalidRedisURL(t *testing.T) {
	previousLogger, previousSugar := utils.Logger, utils.Sugar
	utils.Logger = zap.NewNop()
	utils.Sugar = utils.Logger.Sugar()
	t.Cleanup(func() {
		utils.Logger, utils.Sugar = previousLogger, previousSugar
	})

	c, err := NewAICache(CacheConfig{RedisURL: "://invalid"})
	if err != nil {
		t.Fatalf("NewAICache() error = %v", err)
	}
	if !c.fallback {
		t.Fatal("NewAICache() did not select the in-memory fallback")
	}
	if err := c.Set(context.Background(), "key", "value", time.Minute); err != nil {
		t.Fatalf("Set() after fallback initialization error = %v", err)
	}
}

func newFallbackCache(t *testing.T, defaultTTL time.Duration) *AICache {
	t.Helper()

	c := &AICache{
		config:    CacheConfig{DefaultTTL: defaultTTL},
		keyPrefix: "diagnoxix:ai:",
		fallback:  true,
		memCache:  make(map[string]*CacheEntry),
	}
	t.Cleanup(func() {
		if err := c.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	return c
}

func TestAICacheFallbackOperations(t *testing.T) {
	ctx := context.Background()
	const defaultTTL = time.Minute
	c := newFallbackCache(t, defaultTTL)

	value := map[string]interface{}{"answer": 42}
	start := time.Now()
	if err := c.Set(ctx, "question", value, 0); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	entry := c.memCache[c.keyPrefix+"question"]
	if entry == nil || entry.ExpiresAt.Before(start.Add(defaultTTL)) || entry.ExpiresAt.After(time.Now().Add(defaultTTL)) {
		t.Fatalf("default TTL was not applied: entry = %#v", entry)
	}

	got, found, err := c.Get(ctx, "question")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !found || !reflect.DeepEqual(got, value) {
		t.Fatalf("Get() = (%#v, %t), want (%#v, true)", got, found, value)
	}

	if _, found, err := c.Get(ctx, "missing"); err != nil || found {
		t.Fatalf("Get(missing) = (_, %t, %v), want (_, false, nil)", found, err)
	}

	firstKey := c.GenerateCacheKey("interpret", value)
	if firstKey == "" || firstKey != c.GenerateCacheKey("interpret", value) {
		t.Fatalf("GenerateCacheKey() is empty or unstable: %q", firstKey)
	}
	if firstKey == c.GenerateCacheKey("interpret", map[string]interface{}{"answer": 43}) {
		t.Fatal("GenerateCacheKey() did not change when the input changed")
	}

	if err := c.Delete(ctx, "question"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, found, err := c.Get(ctx, "question"); err != nil || found {
		t.Fatalf("Get() after Delete() = (_, %t, %v), want (_, false, nil)", found, err)
	}

	for _, key := range []string{"one", "two"} {
		if err := c.Set(ctx, key, key, time.Minute); err != nil {
			t.Fatalf("Set(%q) error = %v", key, err)
		}
	}
	stats, err := c.GetStats(ctx)
	if err != nil || stats.TotalKeys != 2 {
		t.Fatalf("GetStats() = (%#v, %v), want TotalKeys = 2", stats, err)
	}
	if err := c.Clear(ctx); err != nil {
		t.Fatalf("Clear() error = %v", err)
	}
	stats, err = c.GetStats(ctx)
	if err != nil || stats.TotalKeys != 0 {
		t.Fatalf("GetStats() after Clear() = (%#v, %v), want TotalKeys = 0", stats, err)
	}
}

func TestAICacheConcurrentExpiredReads(t *testing.T) {
	ctx := context.Background()
	c := newFallbackCache(t, time.Minute)
	if err := c.Set(ctx, "expired", "value", -time.Second); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	const readers = 32
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range readers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, found, err := c.Get(ctx, "expired")
			if err != nil || found {
				t.Errorf("Get(expired) = (_, %t, %v), want (_, false, nil)", found, err)
			}
		}()
	}
	close(start)
	wg.Wait()

	if _, found, err := c.Get(ctx, "expired"); err != nil || found {
		t.Fatalf("Get(expired) after concurrent reads = (_, %t, %v), want (_, false, nil)", found, err)
	}
}

func TestCacheConfigOperationMappings(t *testing.T) {
	ttlConfig := DefaultCacheTTLConfig()
	keyConfig := DefaultCacheKeyConfig()
	tests := []struct {
		operation string
		ttl       time.Duration
		key       string
	}{
		{"lab_interpretation", 2 * time.Hour, "lab:interp"},
		{"symptom_analysis", time.Hour, "symptom:analysis"},
		{"report_summary", 4 * time.Hour, "report:summary"},
		{"image_analysis", 6 * time.Hour, "image:analysis"},
		{"anomaly_detection", 30 * time.Minute, "anomaly:detect"},
		{"lab_package_analysis", 3 * time.Hour, "lab:package"},
		{"automated_report", 8 * time.Hour, "report:auto"},
	}

	for _, tt := range tests {
		t.Run(tt.operation, func(t *testing.T) {
			if got := ttlConfig.GetTTLForOperation(tt.operation); got != tt.ttl {
				t.Errorf("GetTTLForOperation() = %v, want %v", got, tt.ttl)
			}
			if got := keyConfig.GetKeyPrefixForOperation(tt.operation); got != tt.key {
				t.Errorf("GetKeyPrefixForOperation() = %q, want %q", got, tt.key)
			}
		})
	}
	if got := ttlConfig.GetTTLForOperation("unknown"); got != time.Hour {
		t.Errorf("unknown operation TTL = %v, want %v", got, time.Hour)
	}
	if got := keyConfig.GetKeyPrefixForOperation("unknown"); got != "ai:unknown" {
		t.Errorf("unknown operation key = %q, want %q", got, "ai:unknown")
	}
}

func TestCacheMetricsAggregationAndReset(t *testing.T) {
	metrics := NewCacheMetrics()
	metrics.RecordHit(10 * time.Millisecond)
	metrics.RecordMiss(20 * time.Millisecond)
	metrics.RecordError(30 * time.Millisecond)
	metrics.RecordSet(40 * time.Millisecond)
	metrics.RecordDelete(50 * time.Millisecond)

	want := CacheStats{
		Hits: 1, Misses: 1, Errors: 1, Sets: 1, Deletes: 1,
		HitRate: 50, TotalOperations: 5, AvgResponseTime: 30,
	}
	if got := metrics.GetStats(); got != want {
		t.Fatalf("GetStats() = %#v, want %#v", got, want)
	}

	metrics.Reset()
	if got := metrics.GetStats(); got != (CacheStats{}) {
		t.Fatalf("GetStats() after Reset() = %#v, want zero stats", got)
	}
}

func TestCacheMetricsConcurrentRecording(t *testing.T) {
	metrics := NewCacheMetrics()
	const workers = 8
	const recordsPerWorker = 100

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range recordsPerWorker {
				metrics.RecordHit(time.Millisecond)
			}
		}()
	}
	wg.Wait()

	stats := metrics.GetStats()
	if stats.Hits != workers*recordsPerWorker || stats.TotalOperations != workers*recordsPerWorker || stats.HitRate != 100 {
		t.Fatalf("concurrent metrics = %#v, want %d hits/operations and 100%% hit rate", stats, workers*recordsPerWorker)
	}
}
