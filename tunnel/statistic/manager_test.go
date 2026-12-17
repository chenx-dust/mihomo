package statistic

import (
	"testing"
	"time"
)

func waitForCondition(t *testing.T, timeout time.Duration, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func TestManagerStaysIdleWithoutTraffic(t *testing.T) {
	m := &Manager{notify: make(chan struct{}, 1)}
	done := make(chan struct{})
	go func() {
		m.run(time.Hour)
		close(done)
	}()

	m.PushUploaded("DIRECT", 0)
	m.PushDownloaded("PROXY", 0)
	close(m.notify)

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("manager did not remain parked when idle")
	}
}

func TestManagerWakesOnTrafficAndStopsWhenIdle(t *testing.T) {
	m := &Manager{notify: make(chan struct{}, 1)}
	done := make(chan struct{})
	go func() {
		m.run(10 * time.Millisecond)
		close(done)
	}()

	m.PushUploaded("PROXY", 120)
	m.PushDownloaded("DIRECT", 340)
	waitForCondition(t, time.Second, func() bool {
		up, down := m.Now()
		return up == 120 && down == 340 && m.proxyUploadBlip.Load() == 120 && m.proxyDownloadBlip.Load() == 0
	})

	waitForCondition(t, time.Second, func() bool {
		up, down := m.Now()
		return up == 0 && down == 0 && m.proxyUploadBlip.Load() == 0 && m.proxyDownloadBlip.Load() == 0
	})

	m.PushUploaded("DIRECT", 50)
	waitForCondition(t, time.Second, func() bool {
		up, down := m.Now()
		return up == 50 && down == 0
	})

	waitForCondition(t, time.Second, func() bool {
		up, down := m.Now()
		return up == 0 && down == 0
	})

	close(m.notify)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("manager did not stop after traffic returned to idle")
	}
}

func TestManagerZeroValuePushSafe(t *testing.T) {
	m := &Manager{}
	m.PushUploaded("PROXY", 10)
	m.PushDownloaded("DIRECT", 20)
	up, down := m.Total()
	if up != 10 || down != 20 {
		t.Fatalf("unexpected totals: up=%d down=%d", up, down)
	}
}
