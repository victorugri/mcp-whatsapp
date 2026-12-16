package main

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	wmstore "go.mau.fi/whatsmeow/store"
)

func restoreDeviceIdentity(t *testing.T) {
	t.Helper()
	saved := proto.Clone(wmstore.DeviceProps).(*waCompanionReg.DeviceProps)
	t.Cleanup(func() { wmstore.DeviceProps = saved })
}

func envOf(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestApplyDeviceIdentitySetsNameAndPlatform(t *testing.T) {
	restoreDeviceIdentity(t)
	err := applyDeviceIdentity(envOf(map[string]string{
		deviceNameEnv:     "  Correta BOT IA ",
		devicePlatformEnv: "desktop",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got := wmstore.DeviceProps.GetOs(); got != "Correta BOT IA" {
		t.Errorf("Os = %q", got)
	}
	if got := wmstore.DeviceProps.GetPlatformType(); got != waCompanionReg.DeviceProps_DESKTOP {
		t.Errorf("PlatformType = %v", got)
	}
}

func TestApplyDeviceIdentityEmptyKeepsDefaults(t *testing.T) {
	restoreDeviceIdentity(t)
	before := proto.Clone(wmstore.DeviceProps)
	if err := applyDeviceIdentity(envOf(nil)); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(before, wmstore.DeviceProps) {
		t.Error("DeviceProps changed without configuration")
	}
}

func TestApplyDeviceIdentityRejectsInvalidValuesWithoutPartialChange(t *testing.T) {
	cases := map[string]map[string]string{
		"unknown platform": {deviceNameEnv: "Correta", devicePlatformEnv: "TOASTER"},
		"long name":        {deviceNameEnv: "123456789012345678901234567890123456789012345678901", devicePlatformEnv: "CHROME"},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			restoreDeviceIdentity(t)
			before := proto.Clone(wmstore.DeviceProps)
			if err := applyDeviceIdentity(envOf(env)); err == nil {
				t.Fatal("expected an error")
			}
			if !proto.Equal(before, wmstore.DeviceProps) {
				t.Error("DeviceProps changed after an invalid value")
			}
		})
	}
}
