package main

import (
	"errors"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow"
)

func TestLogPairEvent(t *testing.T) {
	for want, item := range map[string]whatsmeow.QRChannelItem{
		"passkey":              {Event: whatsmeow.QRChannelEventPasskeyRequest},
		"pairing: error: boom": {Event: "error", Error: errors.New("boom")},
		"pairing: timeout":     whatsmeow.QRChannelTimeout,
	} {
		var out strings.Builder
		logPairEvent(&out, item)
		if !strings.Contains(out.String(), want) {
			t.Errorf("event %q logged %q, want %q", item.Event, out.String(), want)
		}
	}
}
