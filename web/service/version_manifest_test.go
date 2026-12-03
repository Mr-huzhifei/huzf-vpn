package service

import "testing"

func TestPanelAndXrayVersionChannelsAreIndependent(t *testing.T) {
	panelCurrent := "1.0.0"
	panelRemote := "v1.0.1"
	xrayCurrent := "1.0.0"
	xrayRemote := "v2.0.0"

	if !isNewerVersion(panelRemote, panelCurrent) {
		t.Fatal("expected panel manifest version to update panel independently")
	}
	if !isNewerVersion(xrayRemote, xrayCurrent) {
		t.Fatal("expected Xray manifest version to update the kernel independently")
	}
	if isNewerVersion(xrayCurrent, panelRemote) {
		t.Fatal("Xray version must not be compared to the panel version")
	}
}

func TestNormalizeVersionTag(t *testing.T) {
	if got := normalizeVersionTag(" v1.0.0 "); got != "1.0.0" {
		t.Fatalf("normalizeVersionTag() = %q, want 1.0.0", got)
	}
}
