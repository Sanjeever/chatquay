package credentials

import (
	"crypto/rand"
	"errors"
	"os"
	"testing"
)

func TestSystemCredentialRoundTrip(t *testing.T) {
	if os.Getenv("CHATQUAY_TEST_CREDENTIALS") != "1" {
		t.Skip("set CHATQUAY_TEST_CREDENTIALS=1 to test the system credential store")
	}
	store, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	account := "test/" + rand.Text()
	t.Cleanup(func() {
		if err := store.Delete(account); err != nil && !errors.Is(err, ErrNotFound) {
			t.Error(err)
		}
	})
	if _, err := store.Get(account); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected an unpopulated test account, got %v", err)
	}
	for _, key := range []string{"test-fixture-1", "test-fixture-2"} {
		if err := store.Set(account, key); err != nil {
			t.Fatal(err)
		}
		if read, err := store.Get(account); err != nil || read != key {
			t.Fatalf("credential did not round trip: %v", err)
		}
	}
	if err := store.Delete(account); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(account); !errors.Is(err, ErrNotFound) {
		t.Fatalf("test credential was not removed: %v", err)
	}
}
