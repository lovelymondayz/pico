package middleware

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestRateLimiterUsesAFixedWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// No cleanup goroutine here: it never ends, and the window must work without it.
		rl := &RateLimiter{visitors: map[string]*visitor{}, limit: 2, window: time.Minute}
		want := []bool{true, true, false, false, true}
		for i, ok := range want {
			if got := rl.allow("a"); got != ok {
				t.Errorf("request %d after %d s: got %v, want %v", i+1, i*15, got, ok)
			}
			time.Sleep(15 * time.Second)
		}
		if !rl.allow("b") {
			t.Error("another address is limited too")
		}
	})
}
