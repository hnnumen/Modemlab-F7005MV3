package config

import (
	"strings"
	"testing"

	"modemlab/internal/model"
)

func TestF7005MV3MockPONDefaults(t *testing.T) {
	cfg := NewStore(true).GetPON()
	if cfg.Mode != "xgpon" || cfg.OperatorID != "CMCC" {
		t.Fatalf("expected MV3 default xgpon/CMCC, got %s/%s", cfg.Mode, cfg.OperatorID)
	}
	if cfg.EquipmentID != "ZXHN F7005MV3" || cfg.HardwareVersion != "V3.0" {
		t.Fatalf("unexpected mock equipment identity: %s / %s", cfg.EquipmentID, cfg.HardwareVersion)
	}
	_, err := NewStore(true).PlanPON(model.PONConfig{Mode: "unsupported"})
	if err == nil || !strings.Contains(err.Error(), "F7005MV3") {
		t.Fatalf("expected F7005MV3-specific PON mode error, got %v", err)
	}
}
