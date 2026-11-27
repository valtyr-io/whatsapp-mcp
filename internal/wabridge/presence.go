package wabridge

import (
	"context"
	"errors"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// A read-only bridge only receives, which WhatsApp does not count as activity:
// the phone's Linked devices list keeps the pairing date as "last active", and
// WhatsApp unlinks devices after 30 days of inactivity. A short presence pulse
// (available, then unavailable again) is the least visible activity there is.
// Staying available would show the account as online to contacts and hold back
// notifications on the phone.
const (
	presencePulseInterval = 12 * time.Hour
	presencePulseHold     = 5 * time.Second
)

// startPresencePulse sends a pulse now and, the first time it is called,
// starts a loop that repeats it every presencePulseInterval.
func (b *Bridge) startPresencePulse() {
	go b.pulsePresence()
	b.presenceOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(presencePulseInterval)
			defer ticker.Stop()
			for range ticker.C {
				if b.Client.IsConnected() && b.Client.IsLoggedIn() {
					b.pulsePresence()
				}
			}
		}()
	})
}

func (b *Bridge) pulsePresence() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := b.Client.SendPresence(ctx, types.PresenceAvailable); err != nil {
		if errors.Is(err, whatsmeow.ErrNoPushName) {
			b.Logger.Warnf("Presence pulse skipped: push name not synced yet")
		} else {
			b.Logger.Warnf("Presence pulse failed: %v", err)
		}
		return
	}
	time.Sleep(presencePulseHold)
	if err := b.Client.SendPresence(ctx, types.PresenceUnavailable); err != nil {
		b.Logger.Warnf("Presence pulse could not reset to unavailable: %v", err)
		return
	}
	b.Logger.Infof("Presence pulse sent")
}
