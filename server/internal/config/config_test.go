package config

import (
	"strings"
	"testing"
)

func TestGetEnvAsInt(t *testing.T) {
	t.Run("unset returns default with no error", func(t *testing.T) {
		got, err := getEnvAsInt("TEST_INT_UNSET", 42, 1, 100)
		if err != nil {
			t.Fatalf("getEnvAsInt() error = %v, want nil", err)
		}
		if got != 42 {
			t.Errorf("getEnvAsInt() = %d, want 42", got)
		}
	})

	t.Run("valid value is parsed", func(t *testing.T) {
		t.Setenv("TEST_INT_OK", "123")
		got, err := getEnvAsInt("TEST_INT_OK", 42, 1, 1000)
		if err != nil {
			t.Fatalf("getEnvAsInt() error = %v, want nil", err)
		}
		if got != 123 {
			t.Errorf("getEnvAsInt() = %d, want 123", got)
		}
	})

	t.Run("out-of-range low value errors mentioning the key", func(t *testing.T) {
		t.Setenv("TEST_INT_LOW", "0")
		_, err := getEnvAsInt("TEST_INT_LOW", 42, 1, 100)
		if err == nil {
			t.Fatal("getEnvAsInt() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "TEST_INT_LOW") {
			t.Errorf("error %q does not mention key name", err)
		}
	})

	t.Run("out-of-range high value errors mentioning the key", func(t *testing.T) {
		t.Setenv("TEST_INT_HIGH", "101")
		_, err := getEnvAsInt("TEST_INT_HIGH", 42, 1, 100)
		if err == nil {
			t.Fatal("getEnvAsInt() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "TEST_INT_HIGH") {
			t.Errorf("error %q does not mention key name", err)
		}
	})

	t.Run("garbage value errors", func(t *testing.T) {
		t.Setenv("TEST_INT_BAD", "not-a-number")
		_, err := getEnvAsInt("TEST_INT_BAD", 42, 1, 100)
		if err == nil {
			t.Fatal("getEnvAsInt() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "TEST_INT_BAD") {
			t.Errorf("error %q does not mention key name", err)
		}
	})
}

func TestGetEnvAsBool(t *testing.T) {
	t.Run("unset returns default with no error", func(t *testing.T) {
		got, err := getEnvAsBool("TEST_BOOL_UNSET", true)
		if err != nil {
			t.Fatalf("getEnvAsBool() error = %v, want nil", err)
		}
		if !got {
			t.Error("getEnvAsBool() = false, want default true")
		}
	})

	t.Run("valid true value is parsed", func(t *testing.T) {
		t.Setenv("TEST_BOOL_TRUE", "true")
		got, err := getEnvAsBool("TEST_BOOL_TRUE", false)
		if err != nil {
			t.Fatalf("getEnvAsBool() error = %v, want nil", err)
		}
		if !got {
			t.Error("getEnvAsBool() = false, want true")
		}
	})

	t.Run("valid false value is parsed", func(t *testing.T) {
		t.Setenv("TEST_BOOL_FALSE", "0")
		got, err := getEnvAsBool("TEST_BOOL_FALSE", true)
		if err != nil {
			t.Fatalf("getEnvAsBool() error = %v, want nil", err)
		}
		if got {
			t.Error("getEnvAsBool() = true, want false")
		}
	})

	t.Run("garbage value errors mentioning the key", func(t *testing.T) {
		t.Setenv("TEST_BOOL_BAD", "maybe")
		_, err := getEnvAsBool("TEST_BOOL_BAD", true)
		if err == nil {
			t.Fatal("getEnvAsBool() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "TEST_BOOL_BAD") {
			t.Errorf("error %q does not mention key name", err)
		}
	})
}

func TestGetEnvAsFloat(t *testing.T) {
	t.Run("unset returns default with no error", func(t *testing.T) {
		got, err := getEnvAsFloat("TEST_FLOAT_UNSET", 1.5, -90, 90)
		if err != nil {
			t.Fatalf("getEnvAsFloat() error = %v, want nil", err)
		}
		if got != 1.5 {
			t.Errorf("getEnvAsFloat() = %v, want 1.5", got)
		}
	})

	t.Run("valid value is parsed", func(t *testing.T) {
		t.Setenv("TEST_FLOAT_OK", "-33.75")
		got, err := getEnvAsFloat("TEST_FLOAT_OK", 0, -90, 90)
		if err != nil {
			t.Fatalf("getEnvAsFloat() error = %v, want nil", err)
		}
		if got != -33.75 {
			t.Errorf("getEnvAsFloat() = %v, want -33.75", got)
		}
	})

	t.Run("out-of-range value errors mentioning the key", func(t *testing.T) {
		t.Setenv("TEST_FLOAT_RANGE", "95")
		_, err := getEnvAsFloat("TEST_FLOAT_RANGE", 0, -90, 90)
		if err == nil {
			t.Fatal("getEnvAsFloat() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "TEST_FLOAT_RANGE") {
			t.Errorf("error %q does not mention key name", err)
		}
	})

	t.Run("garbage value errors", func(t *testing.T) {
		t.Setenv("TEST_FLOAT_BAD", "abc")
		_, err := getEnvAsFloat("TEST_FLOAT_BAD", 0, -90, 90)
		if err == nil {
			t.Fatal("getEnvAsFloat() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "TEST_FLOAT_BAD") {
			t.Errorf("error %q does not mention key name", err)
		}
	})
}

func TestMediaPortEnv(t *testing.T) {
	// mediaPortEnv reads MEDIA_PORT first and falls back to the legacy
	// AUDIO_PORT; both default to 8081 when unset.

	t.Run("neither set returns default 8081", func(t *testing.T) {
		// Empty values are treated as unset by both helpers, so the test
		// is robust against the host environment defining these vars.
		t.Setenv("MEDIA_PORT", "")
		t.Setenv("AUDIO_PORT", "")

		got, err := mediaPortEnv()
		if err != nil {
			t.Fatalf("mediaPortEnv() error = %v, want nil", err)
		}
		if got != 8081 {
			t.Errorf("mediaPortEnv() = %d, want 8081", got)
		}
	})

	t.Run("MEDIA_PORT wins when both are set", func(t *testing.T) {
		t.Setenv("MEDIA_PORT", "9001")
		t.Setenv("AUDIO_PORT", "9002")

		got, err := mediaPortEnv()
		if err != nil {
			t.Fatalf("mediaPortEnv() error = %v, want nil", err)
		}
		if got != 9001 {
			t.Errorf("mediaPortEnv() = %d, want 9001 (MEDIA_PORT should win)", got)
		}
	})

	t.Run("AUDIO_PORT applies when MEDIA_PORT is unset", func(t *testing.T) {
		t.Setenv("AUDIO_PORT", "9003")

		got, err := mediaPortEnv()
		if err != nil {
			t.Fatalf("mediaPortEnv() error = %v, want nil", err)
		}
		if got != 9003 {
			t.Errorf("mediaPortEnv() = %d, want 9003", got)
		}
	})

	t.Run("invalid MEDIA_PORT errors mentioning the key", func(t *testing.T) {
		t.Setenv("MEDIA_PORT", "abc")

		_, err := mediaPortEnv()
		if err == nil {
			t.Fatal("mediaPortEnv() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "MEDIA_PORT") {
			t.Errorf("error %q does not mention key name", err)
		}
	})

	t.Run("out-of-range AUDIO_PORT errors mentioning the key", func(t *testing.T) {
		t.Setenv("AUDIO_PORT", "70000")

		_, err := mediaPortEnv()
		if err == nil {
			t.Fatal("mediaPortEnv() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "AUDIO_PORT") {
			t.Errorf("error %q does not mention key name", err)
		}
	})
}
