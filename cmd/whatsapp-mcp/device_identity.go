package main

// Fork-only file: lets the operator choose how this companion device appears
// under WhatsApp > Linked devices. whatsmeow sends store.DeviceProps only in
// the pairing handshake, so a change takes effect on the next pairing; an
// already linked device keeps the name and icon it was paired with.

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	wmstore "go.mau.fi/whatsmeow/store"
)

const (
	deviceNameEnv     = "WHATSAPP_MCP_DEVICE_NAME"
	devicePlatformEnv = "WHATSAPP_MCP_DEVICE_PLATFORM"
	maxDeviceNameLen  = 50
)

func init() {
	if err := applyDeviceIdentity(os.Getenv); err != nil {
		fmt.Fprintf(os.Stderr, "warning: %v; keeping the default linked-device identity\n", err)
	}
}

// applyDeviceIdentity sets the linked-device name and platform type from the
// environment. Nothing changes unless every supplied value is valid.
func applyDeviceIdentity(getenv func(string) string) error {
	name := strings.TrimSpace(getenv(deviceNameEnv))
	platform := strings.ToUpper(strings.TrimSpace(getenv(devicePlatformEnv)))
	if name == "" && platform == "" {
		return nil
	}
	if utf8.RuneCountInString(name) > maxDeviceNameLen {
		return fmt.Errorf("%s is longer than %d characters", deviceNameEnv, maxDeviceNameLen)
	}
	var platformType waCompanionReg.DeviceProps_PlatformType
	if platform != "" {
		value, ok := waCompanionReg.DeviceProps_PlatformType_value[platform]
		if !ok {
			return fmt.Errorf("%s=%q is not a known platform type (for example DESKTOP, CHROME, EDGE, FIREFOX, SAFARI)", devicePlatformEnv, platform)
		}
		platformType = waCompanionReg.DeviceProps_PlatformType(value)
	}
	if name != "" {
		wmstore.DeviceProps.Os = &name
	}
	if platform != "" {
		wmstore.DeviceProps.PlatformType = platformType.Enum()
	}
	return nil
}
