//go:build linux

package main

import (
	"sync"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// ptzCacheTTL is the time-to-live for PTZ cache entries.
const ptzCacheTTL = 2 * time.Second

// lastFrameCache holds the most recent streamed frame. capturedAt is the Set
// time; a frame placed into data without Set keeps a zero capturedAt and is
// never fresh.
type lastFrameCache struct {
	mu         sync.RWMutex
	data       []byte
	capturedAt time.Time
}

func (f *lastFrameCache) Get() []byte {
	f.mu.RLock()
	data := make([]byte, len(f.data))
	copy(data, f.data)
	f.mu.RUnlock()

	return data
}

func (f *lastFrameCache) Set(data []byte) {
	f.mu.Lock()
	f.data = data
	f.capturedAt = time.Now()
	f.mu.Unlock()
}

// Touch marks the cached frame as current again without replacing it: the
// capture produced a byte-identical repeat, so the frame is still the live
// view. An empty cache stays empty and not fresh.
func (f *lastFrameCache) Touch() {
	f.mu.Lock()
	if len(f.data) > 0 {
		f.capturedAt = time.Now()
	}
	f.mu.Unlock()
}

// Fresh returns a copy of the cached frame only when one exists and its age
// is within maxAge; the zero value reports not-fresh.
func (f *lastFrameCache) Fresh(maxAge time.Duration) ([]byte, bool) {
	now := time.Now()

	f.mu.RLock()
	defer f.mu.RUnlock()

	if len(f.data) == 0 || now.Sub(f.capturedAt) > maxAge {
		return nil, false
	}

	data := make([]byte, len(f.data))
	copy(data, f.data)

	return data, true
}

// Clear drops the cached frame. Called when the camera disappears so a
// snapshot cannot serve a stale image from a device that is no longer there.
func (f *lastFrameCache) Clear() {
	f.mu.Lock()
	f.data = nil
	f.capturedAt = time.Time{}
	f.mu.Unlock()
}

// ttlCache is a tiny generic TTL cache: Get reports whether the entry is
// still fresh, Set stores a value with a fresh deadline, Invalidate forces a
// miss. The zero value is ready to use.
type ttlCache[T any] struct {
	mu        sync.RWMutex
	value     T
	expiresAt time.Time
}

func (c *ttlCache[T]) Get() (T, bool) {
	now := time.Now()

	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.value, now.Before(c.expiresAt)
}

func (c *ttlCache[T]) Set(value T, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.value = value
	c.expiresAt = time.Now().Add(ttl)
}

func (c *ttlCache[T]) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.expiresAt = time.Time{}
}

// ptzCache memoizes the last-synced PTZ position so panel renders don't hit
// v4l2-ctl on every keystroke.
type ptzCache = ttlCache[pixy.PTZValues]
