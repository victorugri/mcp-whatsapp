package main

// Fork-only file: says on stderr why a pairing attempt did not finish.
// Without it a passkey request, which this server cannot answer, looks the
// same as nobody typing the code.

import (
	"fmt"
	"io"

	"go.mau.fi/whatsmeow"
)

func logPairEvent(w io.Writer, item whatsmeow.QRChannelItem) {
	switch {
	case item.Event == whatsmeow.QRChannelEventPasskeyRequest:
		fmt.Fprintln(w, "pairing: WhatsApp asked for the account's passkey, which this server cannot provide")
	case item.Error != nil:
		fmt.Fprintf(w, "pairing: %s: %v\n", item.Event, item.Error)
	default:
		fmt.Fprintf(w, "pairing: %s\n", item.Event)
	}
}
