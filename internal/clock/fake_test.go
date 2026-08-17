package clock

import (
	"testing"
	"time"
)

func TestFakeNow(t *testing.T) {
	base := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)
	f := NewFake(base)
	if !f.Now().Equal(base) {
		t.Fatalf("Now = %v want %v", f.Now(), base)
	}
}

func TestFakeAdvance(t *testing.T) {
	base := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)
	f := NewFake(base)
	f.Advance(2 * time.Hour)
	want := base.Add(2 * time.Hour)
	if !f.Now().Equal(want) {
		t.Fatalf("Now = %v want %v", f.Now(), want)
	}
}

func TestFakeSet(t *testing.T) {
	f := NewFake(time.Unix(0, 0))
	target := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f.Set(target)
	if !f.Now().Equal(target) {
		t.Fatalf("Now = %v want %v", f.Now(), target)
	}
}

func TestSystemNow(t *testing.T) {
	s := System{}
	before := time.Now()
	got := s.Now()
	after := time.Now()
	if got.Before(before) || got.After(after) {
		t.Fatalf("System.Now = %v not within [%v,%v]", got, before, after)
	}
}
