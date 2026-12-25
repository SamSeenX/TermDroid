package bridge

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseMDNSServices(t *testing.T) {
	sample := `List of discovered mdns services
adb-R5CR123456-abcde	_adb-tls-connect._tcp	192.168.1.42:37891
adb-R5CR123456-abcde	_adb-tls-pairing._tcp	192.168.1.42:41001
adb-PIXEL7-xyz	_adb-tls-connect._tcp	192.168.1.88:44112
adb-R5CR123456-abcde	_adb-tls-connect._tcp	192.168.1.42:37891
`
	got := ParseMDNSServices(sample)
	want := []string{"192.168.1.42:37891", "192.168.1.88:44112"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseMDNSServices() = %v, want %v", got, want)
	}
}

func TestParseMDNSServicesEmpty(t *testing.T) {
	if got := ParseMDNSServices("List of discovered mdns services\n"); len(got) != 0 {
		t.Fatalf("expected empty slice, got %v", got)
	}
}

func TestSaveLastWirelessTargetPreservesPIN(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	if err := SaveConfig(Config{SavedPIN: "1234"}); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	if err := SaveLastWirelessTarget("192.168.1.50:5555"); err != nil {
		t.Fatalf("SaveLastWirelessTarget failed: %v", err)
	}

	cfg := LoadConfig()
	if cfg.SavedPIN != "1234" {
		t.Fatalf("SavedPIN = %q, want %q", cfg.SavedPIN, "1234")
	}
	if cfg.LastWirelessTarget != "192.168.1.50:5555" {
		t.Fatalf("LastWirelessTarget = %q, want %q", cfg.LastWirelessTarget, "192.168.1.50:5555")
	}
}

func TestDeviceDisplayFormatting(t *testing.T) {
	dev := DeviceInfo{
		ID:    "adb-1A121FDEE008TD-E2ekpZ._adb-tls-connect._tcp",
		Model: "Pixel_6_Pro",
	}
	if got := dev.DisplayModel(); got != "Pixel 6 Pro" {
		t.Fatalf("DisplayModel() = %q, want %q", got, "Pixel 6 Pro")
	}
	if got := dev.DisplayID(); got != "1A121FDEE008TD" {
		t.Fatalf("DisplayID() = %q, want %q", got, "1A121FDEE008TD")
	}
}

func TestSaveLastWirelessTargetMultipleMRUAndCap(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	// Seed a legacy config with only LastWirelessTarget.
	if err := SaveConfig(Config{LastWirelessTarget: "10.0.0.5:5555"}); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	if err := SaveLastWirelessTarget("192.168.1.50:5555"); err != nil {
		t.Fatalf("SaveLastWirelessTarget failed: %v", err)
	}
	// Re-saving the older office IP moves it to the front without duplicating.
	if err := SaveLastWirelessTarget("10.0.0.5:5555"); err != nil {
		t.Fatalf("SaveLastWirelessTarget failed: %v", err)
	}

	got := LoadConfig().CachedWirelessTargets()
	want := []string{"10.0.0.5:5555", "192.168.1.50:5555"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CachedWirelessTargets() = %v, want %v", got, want)
	}

	for i := 0; i < 12; i++ {
		if err := SaveLastWirelessTarget(fmt.Sprintf("192.168.2.%d:5555", i)); err != nil {
			t.Fatalf("SaveLastWirelessTarget(%d) failed: %v", i, err)
		}
	}

	cfg := LoadConfig()
	if len(cfg.RecentWirelessTargets) != maxRecentWirelessTargets {
		t.Fatalf("len(RecentWirelessTargets) = %d, want %d", len(cfg.RecentWirelessTargets), maxRecentWirelessTargets)
	}
	if cfg.LastWirelessTarget != "192.168.2.11:5555" {
		t.Fatalf("LastWirelessTarget = %q, want %q", cfg.LastWirelessTarget, "192.168.2.11:5555")
	}
}
