package collector

import (
	"strings"
	"testing"

	"modemlab/internal/model"
)

// Guard the F7005MV3 board-level mock data against accidental TV3 regressions.
func TestF7005MV3MockBoardData(t *testing.T) {
	c := &Collector{mock: true}
	hw := c.CollectHardwareStatus(model.HardwareConfig{})
	if got := len(hw.MTD); got != 5 {
		t.Fatalf("expected 5 F7005MV3 MTD partitions, got %d", got)
	}
	wantMTD := map[string]uint64{
		"u-boot":          3 << 20,
		"others":          2 << 20,
		"parameter tags":  2 << 20,
		"kernel":          16 << 20,
		"ubi":             233 << 20,
	}
	for _, p := range hw.MTD {
		want, ok := wantMTD[p.Name]
		if !ok || want != p.SizeBytes {
			t.Fatalf("unexpected MTD partition %s (%d bytes)", p.Name, p.SizeBytes)
		}
	}
	if len(hw.LEDs) != 9 {
		t.Fatalf("expected 9 F7005MV3 LED nodes, got %d", len(hw.LEDs))
	}
	for _, name := range []string{"green:power", "green:pon", "red:los", "green:usb1", "green:usb2", "green:lan1", "green:lan4"} {
		found := false
		for _, led := range hw.LEDs {
			if led.Name == name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing F7005MV3 LED %s", name)
		}
	}
	diag := c.CollectDiag()
	if !strings.Contains(diag.LogRaw, "F7005MV3") || strings.Contains(diag.LogRaw, "F7005TV3") {
		t.Fatalf("unexpected model in diagnostic mock log: %s", diag.LogRaw)
	}
	pon := mockPONDetail()
	if pon.Factory.Model != "ZTE ZXHN F7005MV3" || pon.Factory.HWVer != "V3.0" {
		t.Fatalf("unexpected mock PON factory info: %+v", pon.Factory)
	}
	if pon.Optical.CalibPartition != "mtd2" || pon.Optical.CalibSource != "bob_GN28L96_gpon.bin" {
		t.Fatalf("unexpected mock calibration info: %+v", pon.Optical)
	}
}
