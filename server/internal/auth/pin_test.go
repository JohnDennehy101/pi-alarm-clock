package auth

import (
	"testing"
)

func TestVerifyPIN(t *testing.T) {
	tests := []struct {
		name     string
		supplied string
		actual   string
		want     bool
	}{
		{
			name:     "correct PIN",
			supplied: "042719",
			actual:   "042719",
			want:     true,
		},
		{
			name:     "wrong PIN of the same length",
			supplied: "042718",
			actual:   "042719",
			want:     false,
		},
		{
			// The length guard runs before the constant-time compare, so a
			// wrong-length input must return false without panicking.
			name:     "wrong-length input returns false without panic",
			supplied: "4271",
			actual:   "042719",
			want:     false,
		},
		{
			name:     "wrong-length input longer than actual",
			supplied: "0427199",
			actual:   "042719",
			want:     false,
		},
		{
			name:     "empty input against non-empty actual",
			supplied: "",
			actual:   "042719",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := VerifyPIN(tt.supplied, tt.actual); got != tt.want {
				t.Errorf("VerifyPIN(%q, %q) = %v, want %v",
					tt.supplied, tt.actual, got, tt.want)
			}
		})
	}
}

func TestNewPINFormat(t *testing.T) {
	// Only the format is asserted, not the value: the PIN is random.
	pin := NewPIN()

	if len(pin) != 6 {
		t.Fatalf("NewPIN() length = %d, want 6", len(pin))
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			t.Fatalf("NewPIN() = %q contains non-digit %q", pin, r)
		}
	}
}
