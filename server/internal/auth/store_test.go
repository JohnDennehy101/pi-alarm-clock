package auth

import (
	"path/filepath"
	"testing"
	"time"
)

func newTestStore(t *testing.T) (*Store, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "devices.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore(%q) error = %v", path, err)
	}
	return store, path
}

func TestStoreOpenMissingFile(t *testing.T) {
	store, _ := newTestStore(t)

	if got := store.List(); len(got) != 0 {
		t.Errorf("List() on fresh store = %d devices, want 0", len(got))
	}
}

func TestStorePairAndVerify(t *testing.T) {
	store, _ := newTestStore(t)

	device, token, err := store.Pair("phone")
	if err != nil {
		t.Fatalf("Pair() error = %v", err)
	}
	if token == "" {
		t.Fatal("Pair() returned empty token")
	}
	if device.ID == "" || device.Name != "phone" {
		t.Errorf("Pair() returned unexpected device: %+v", device)
	}

	pairLastSeen := device.LastSeen

	verified, ok := store.Verify(token)
	if !ok {
		t.Fatal("Verify(token) = false, want true for freshly paired token")
	}
	if verified.ID != device.ID {
		t.Errorf("Verify() device ID = %q, want %q", verified.ID, device.ID)
	}

	// Verify refreshes LastSeen; sleep briefly so the clock advances.
	time.Sleep(2 * time.Millisecond)
	verified, ok = store.Verify(token)
	if !ok {
		t.Fatal("second Verify(token) = false, want true")
	}
	if !verified.LastSeen.After(pairLastSeen) {
		t.Errorf("LastSeen = %v, want after pair time %v",
			verified.LastSeen, pairLastSeen)
	}
}

func TestStoreVerifyWrongToken(t *testing.T) {
	store, _ := newTestStore(t)

	if _, _, err := store.Pair("phone"); err != nil {
		t.Fatalf("Pair() error = %v", err)
	}

	if _, ok := store.Verify("dt_definitely-not-a-valid-token"); ok {
		t.Error("Verify(wrong token) = true, want false")
	}
}

func TestStoreRevoke(t *testing.T) {
	store, _ := newTestStore(t)

	device, token, err := store.Pair("phone")
	if err != nil {
		t.Fatalf("Pair() error = %v", err)
	}

	// Revoke of an unknown id returns false.
	if store.Revoke("no-such-id") {
		t.Error("Revoke(unknown id) = true, want false")
	}

	if !store.Revoke(device.ID) {
		t.Fatal("Revoke(paired id) = false, want true")
	}

	if _, ok := store.Verify(token); ok {
		t.Error("Verify after Revoke = true, want false")
	}
	if got := store.List(); len(got) != 0 {
		t.Errorf("List() after Revoke = %d devices, want 0", len(got))
	}
}

func TestStoreListStripsTokenHash(t *testing.T) {
	store, _ := newTestStore(t)

	if _, _, err := store.Pair("phone"); err != nil {
		t.Fatalf("Pair() error = %v", err)
	}

	list := store.List()
	if len(list) != 1 {
		t.Fatalf("List() length = %d, want 1", len(list))
	}
	if list[0].TokenHash != "" {
		t.Errorf("List() exposed TokenHash %q, want empty", list[0].TokenHash)
	}
	if list[0].ID == "" {
		t.Error("List() entry has empty ID")
	}
}

func TestStorePersistsAcrossReopen(t *testing.T) {
	store, path := newTestStore(t)

	device, token, err := store.Pair("phone")
	if err != nil {
		t.Fatalf("Pair() error = %v", err)
	}

	// A second Store on the same path must see the paired device.
	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore(%q) after Pair error = %v", path, err)
	}

	if _, ok := reopened.Verify(token); !ok {
		t.Error("Verify(token) on reopened store = false, want true (round-trip)")
	}

	list := reopened.List()
	if len(list) != 1 || list[0].ID != device.ID {
		t.Errorf("reopened List() = %+v, want device %q", list, device.ID)
	}
}
