package handler

import (
	"context"
	"math"
	"net/http"
	"testing"
	"time"
)

func TestFloat16RoundTripAndDot(t *testing.T) {
	t.Parallel()

	// 正規化数と 0
	samples := []float32{0, -0, 1, -1, 0.5, -0.5, 0.12345, -0.98765, 1e-4, -1e-4}
	for _, s := range samples {
		h := float32ToFloat16(s)
		got := float16Table[h]
		tol := math.Max(1e-3*math.Abs(float64(s)), 1e-7)
		if math.Abs(float64(got-s)) > tol {
			t.Fatalf("float16 roundtrip(%g) = %g (diff %g > tol %g)", s, got, math.Abs(float64(got-s)), tol)
		}
	}

	// 非正規化数（subnormal）と丸め境界の厳密チェック
	exactCases := []struct {
		name string
		in   float32
		want uint16
	}{
		{name: "min normal 2^-14", in: float32(math.Ldexp(1, -14)), want: 0x0400},
		{name: "largest subnormal 2^-15", in: float32(math.Ldexp(1, -15)), want: 0x0200},
		{name: "negative subnormal -2^-15", in: float32(-math.Ldexp(1, -15)), want: 0x8200},
		{name: "mid subnormal 2^-20", in: float32(math.Ldexp(1, -20)), want: 0x0010},
		{name: "smallest subnormal 2^-24", in: float32(math.Ldexp(1, -24)), want: 0x0001},
		{name: "halfway to even 2^-25 -> 0", in: float32(math.Ldexp(1, -25)), want: 0x0000},
		{name: "just above 2^-25 -> 2^-24", in: float32(math.Ldexp(1.5, -25)), want: 0x0001},
		{name: "underflow 2^-30 -> 0", in: float32(math.Ldexp(1, -30)), want: 0x0000},
	}
	for _, tc := range exactCases {
		got := float32ToFloat16(tc.in)
		if got != tc.want {
			t.Fatalf("%s: float32ToFloat16(%g) = 0x%04x, want 0x%04x", tc.name, tc.in, got, tc.want)
		}
		if back := float16Table[got]; tc.want != 0 && math.Abs(float64(back-tc.in)) > math.Abs(float64(tc.in))*0.5+1e-8 {
			t.Fatalf("%s: roundtrip back = %g, in = %g", tc.name, back, tc.in)
		}
	}

	vec, err := normalizeVector([]float32{0.3, -0.4, 0.5, -0.7})
	if err != nil {
		t.Fatalf("normalizeVector: %v", err)
	}
	raw := encodeFloat16Vector(vec)
	decoded, err := decodeFloat16Vector(raw, len(vec))
	if err != nil {
		t.Fatalf("decodeFloat16Vector: %v", err)
	}
	dot, ok := dotFloat32Float16(vec, decoded)
	if !ok {
		t.Fatal("dotFloat32Float16 returned ok=false")
	}
	if math.Abs(dot-1.0) > 1e-3 {
		t.Fatalf("self dot product = %g, want ~1.0", dot)
	}
}

func TestParseRetryAfter(t *testing.T) {
	t.Parallel()

	if got := parseRetryAfter("10"); got != 10*time.Second {
		t.Fatalf("parseRetryAfter(10) = %v, want 10s", got)
	}
	if got := parseRetryAfter("0"); got != 0 {
		t.Fatalf("parseRetryAfter(0) = %v, want 0", got)
	}
	if got := parseRetryAfter("invalid"); got != 0 {
		t.Fatalf("parseRetryAfter(invalid) = %v, want 0", got)
	}
	future := time.Now().UTC().Add(5 * time.Second).Format(http.TimeFormat)
	if got := parseRetryAfter(future); got <= 0 || got > 6*time.Second {
		t.Fatalf("parseRetryAfter(http-date) = %v, want (0, 6s]", got)
	}
}

func TestFakeEmbedderDeterministic(t *testing.T) {
	t.Parallel()
	f := NewFakeEmbedder(0)
	a, err := f.EmbedText(context.Background(), "Go のテストコンテナ")
	if err != nil {
		t.Fatalf("EmbedText: %v", err)
	}
	b, err := f.EmbedText(context.Background(), "Go のテストコンテナ")
	if err != nil {
		t.Fatalf("EmbedText: %v", err)
	}
	encoded := make([]uint16, len(b))
	for i, x := range b {
		encoded[i] = float32ToFloat16(x)
	}
	dot, ok := dotFloat32Float16(a, encoded)
	if !ok || math.Abs(dot-1.0) > 1e-3 {
		t.Fatalf("same text similarity = %g (ok=%v), want ~1.0", dot, ok)
	}
}
