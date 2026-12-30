package auth

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestStoreOpenCorruptedJSON verifies that OpenStore returns an error
// when the store file contains malformed JSON.
func TestStoreOpenCorruptedJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.json")
	if err := os.WriteFile(path, []byte("{not valid json"), 0o600); err != nil {
		t.Fatalf("writing corrupted store: %v", err)
	}

	if _, err := OpenStore(path); err == nil {
		t.Error("OpenStore with corrupted JSON succeeded, want error")
	}
}

// TestStoreOpenNullJSON verifies that OpenStore treats a `null` JSON
// file as an empty store (the nil slice is normalised to empty).
func TestStoreOpenNullJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.json")
	if err := os.WriteFile(path, []byte("null"), 0o600); err != nil {
		t.Fatalf("writing null store: %v", err)
	}

	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore with null JSON: %v", err)
	}

	if got := store.List(); len(got) != 0 {
		t.Errorf("List() on null-JSON store = %d devices, want 0", len(got))
	}
}

// TestStoreOpenEmptyArray verifies that OpenStore treats an empty JSON
// array as an empty store.
func TestStoreOpenEmptyArray(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.json")
	if err := os.WriteFile(path, []byte("[]"), 0o600); err != nil {
		t.Fatalf("writing empty array store: %v", err)
	}

	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore with empty array: %v", err)
	}

	if got := store.List(); len(got) != 0 {
		t.Errorf("List() on empty-array store = %d devices, want 0", len(got))
	}
}

// TestStorePairPersistFailureRollsBack verifies that when persist fails
// during Pair (e.g. read-only directory), the device is removed from
// the in-memory slice and the error is returned.
func TestStorePairPersistFailureRollsBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "devices.json")

	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}

	// Make the directory read-only so persist fails.
	if err := os.Chmod(dir, 0o500); err != nil { // #nosec G302 -- deliberate: the read-only directory is the condition under test.
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) }) // #nosec G302 -- test cleanup restoring the temp dir's owner-only permissions.

	_, _, err = store.Pair("phone")
	if err == nil {
		t.Error("Pair with read-only directory succeeded, want error")
	}

	// The failed pair must not leave a device in memory.
	if got := store.List(); len(got) != 0 {
		t.Errorf("List() after failed Pair = %d devices, want 0 (rolled back)", len(got))
	}
}

// TestStoreRevokePersistFailureKeepsDevice verifies that when persist
// fails during Revoke, the device stays in the in-memory slice (the
// in-memory state continues to match the persisted state).
//
// DEFECT (documented, not fixed): Revoke returns false on persist
// failure, which is ambiguous — the caller cannot distinguish "device
// not found" from "persist failed". A separate change should return an
// error instead of a bool.
func TestStoreRevokePersistFailureKeepsDevice(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "devices.json")

	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}

	device, token, err := store.Pair("phone")
	if err != nil {
		t.Fatalf("Pair: %v", err)
	}

	// Make the directory read-only so persist fails.
	if err := os.Chmod(dir, 0o500); err != nil { // #nosec G302 -- deliberate: the read-only directory is the condition under test.
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) }) // #nosec G302 -- test cleanup restoring the temp dir's owner-only permissions.

	if store.Revoke(device.ID) {
		t.Error("Revoke with read-only directory succeeded, want false")
	}

	// The device must still be in memory (persist failed, so the
	// in-memory state was not changed).
	if got := store.List(); len(got) != 1 {
		t.Errorf("List() after failed Revoke = %d devices, want 1 (kept)", len(got))
	}

	// The token must still verify.
	if _, ok := store.Verify(token); !ok {
		t.Error("Verify after failed Revoke = false, want true (device kept)")
	}
}

// TestStoreMultipleDevices verifies pairing, listing, verifying, and
// revoking with multiple devices.
func TestStoreMultipleDevices(t *testing.T) {
	store, _ := newTestStore(t)

	dev1, tok1, err := store.Pair("phone")
	if err != nil {
		t.Fatalf("Pair(phone): %v", err)
	}

	dev2, tok2, err := store.Pair("tablet")
	if err != nil {
		t.Fatalf("Pair(tablet): %v", err)
	}

	if dev1.ID == dev2.ID {
		t.Error("two paired devices have the same ID")
	}

	list := store.List()
	if len(list) != 2 {
		t.Fatalf("List() = %d devices, want 2", len(list))
	}

	// Both tokens verify.
	if _, ok := store.Verify(tok1); !ok {
		t.Error("Verify(tok1) = false, want true")
	}
	if _, ok := store.Verify(tok2); !ok {
		t.Error("Verify(tok2) = false, want true")
	}

	// Revoke one, the other still works.
	if !store.Revoke(dev1.ID) {
		t.Error("Revoke(dev1) = false, want true")
	}

	if _, ok := store.Verify(tok1); ok {
		t.Error("Verify(tok1) after revoke = true, want false")
	}
	if _, ok := store.Verify(tok2); !ok {
		t.Error("Verify(tok2) after revoking dev1 = false, want true")
	}

	list = store.List()
	if len(list) != 1 || list[0].ID != dev2.ID {
		t.Errorf("List() after revoke = %+v, want only dev2", list)
	}
}

// TestStoreVerifyLastSeenNotPersisted documents that Verify updates
// LastSeen in memory but does NOT persist to disk. The updated LastSeen
// is lost on restart unless a subsequent Pair or Revoke triggers a
// persist.
//
// DEFECT (documented, not fixed): LastSeen is written to disk only as a
// side effect of Pair or Revoke, not when Verify updates it. Whether
// this is intentional (avoiding a write on every API call) or an
// oversight requires a separate decision.
func TestStoreVerifyLastSeenNotPersisted(t *testing.T) {
	store, path := newTestStore(t)

	device, token, err := store.Pair("phone")
	if err != nil {
		t.Fatalf("Pair: %v", err)
	}

	pairTime := device.LastSeen

	// Verify updates LastSeen in memory.
	time.Sleep(2 * time.Millisecond)
	verified, ok := store.Verify(token)
	if !ok {
		t.Fatal("Verify = false, want true")
	}
	if !verified.LastSeen.After(pairTime) {
		t.Fatal("Verify did not update LastSeen in memory")
	}

	// Reopen the store — the updated LastSeen was NOT persisted.
	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore after Verify: %v", err)
	}

	list := reopened.List()
	if len(list) != 1 {
		t.Fatalf("reopened List() = %d devices, want 1", len(list))
	}

	// The persisted LastSeen is the pair time, not the verify time.
	if !list[0].LastSeen.Equal(pairTime) {
		t.Errorf(
			"persisted LastSeen = %v, want pair time %v (Verify does not persist)",
			list[0].LastSeen,
			pairTime,
		)
	}
}

// TestStorePairEmptyName verifies that Pair accepts an empty name
// (no validation at the store level — validation is the API layer's
// responsibility).
func TestStorePairEmptyName(t *testing.T) {
	store, _ := newTestStore(t)

	device, _, err := store.Pair("")
	if err != nil {
		t.Fatalf("Pair with empty name: %v", err)
	}

	if device.Name != "" {
		t.Errorf("Pair(\"\") device.Name = %q, want empty", device.Name)
	}
}

// TestStoreRevokeUnknownID verifies that Revoke returns false for an
// unknown device ID without modifying the store.
func TestStoreRevokeUnknownID(t *testing.T) {
	store, _ := newTestStore(t)

	if _, _, err := store.Pair("phone"); err != nil {
		t.Fatalf("Pair: %v", err)
	}

	if store.Revoke("nonexistent-id") {
		t.Error("Revoke(unknown) = true, want false")
	}

	if got := store.List(); len(got) != 1 {
		t.Errorf("List() after failed Revoke = %d devices, want 1 (unchanged)", len(got))
	}
}

// TestStorePersistFilePermissions verifies that the persisted store
// file has 0o600 permissions (owner read/write only).
func TestStorePersistFilePermissions(t *testing.T) {
	store, path := newTestStore(t)

	if _, _, err := store.Pair("phone"); err != nil {
		t.Fatalf("Pair: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%q): %v", path, err)
	}

	perm := info.Mode().Perm()
	if perm != 0o600 {
		t.Errorf("store file permissions = %o, want 600", perm)
	}
}
