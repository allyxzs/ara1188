package main

import "testing"

func TestDemoPlan(t *testing.T) {
	s, err := SupportPlan(DemoCheckin())
	if err != nil {
		t.Fatal(err)
	}
	if s.Level != "tender" || len(s.Reconnect) != 4 || s.Reconnect[0].Name != "Marina" {
		t.Fatalf("unexpected %+v", s)
	}
	if s.Breathing.Cycles != 6 {
		t.Fatal("breathing")
	}
}
func TestUrgentFirst(t *testing.T) {
	in := DemoCheckin()
	in.SafeNow = false
	s, _ := SupportPlan(in)
	if s.Level != "urgent" || s.Steps[0] != "urgent" {
		t.Fatalf("urgent not first: %+v", s)
	}
}
func TestValidation(t *testing.T) {
	in := DemoCheckin()
	in.Intensity = 11
	if _, err := SupportPlan(in); err == nil {
		t.Fatal("expected error")
	}
	in = DemoCheckin()
	in.Preference = "party"
	if _, err := SupportPlan(in); err == nil {
		t.Fatal("expected preference error")
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG(DemoCheckin()) != ChartSVG(DemoCheckin()) {
		t.Fatal("chart not deterministic")
	}
}
