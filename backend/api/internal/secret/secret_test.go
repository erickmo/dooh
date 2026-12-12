package secret

import "testing"

func TestSealOpenRoundTrip(t *testing.T) {
	box, err := NewBox("a-long-test-passphrase-of-32-chars")
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := box.Seal("my-api-secret")
	if err != nil {
		t.Fatal(err)
	}
	if sealed == "my-api-secret" {
		t.Fatal("secret was stored in plain text")
	}
	plain, err := box.Open(sealed)
	if err != nil || plain != "my-api-secret" {
		t.Fatalf("Open = %q, %v; want my-api-secret", plain, err)
	}
}

func TestEmptyStaysEmpty(t *testing.T) {
	box, _ := NewBox("a-long-test-passphrase-of-32-chars")
	sealed, _ := box.Seal("")
	if sealed != "" {
		t.Fatalf("Seal(\"\") = %q, want empty", sealed)
	}
	if plain, err := box.Open(""); err != nil || plain != "" {
		t.Fatalf("Open(\"\") = %q, %v", plain, err)
	}
}

func TestWrongPassphraseFails(t *testing.T) {
	a, _ := NewBox("first-passphrase-that-is-long-enough")
	b, _ := NewBox("other-passphrase-that-is-long-enough")
	sealed, _ := a.Seal("value")
	if _, err := b.Open(sealed); err == nil {
		t.Fatal("expected an error with the wrong passphrase")
	}
}
