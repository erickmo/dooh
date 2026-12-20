package midtrans

import "testing"

// The vector is SHA-512 of "DOOH-0123456789abcdef" + "200" + "70000.00" + "sb-test-key", computed with sha512sum,
// not with this package, so the test checks the formula and not only itself.
const vectorSignature = "c2371d5384e5e20306602046994be6660abdc5f215f26602abb5b03fb61f43a679c8eef60f3d9367b3c78a5f619063640c4de389c12500c954a29898ed5643ee"

func TestNotificationSignatureMatchesMidtrans(t *testing.T) {
	c := New("sb-test-key", Sandbox)
	if !c.NotificationValid("DOOH-0123456789abcdef", "200", "70000.00", vectorSignature) {
		t.Fatal("the signature Midtrans would send is refused")
	}
	// the hex may arrive in capitals; that is the same signature
	if !c.NotificationValid("DOOH-0123456789abcdef", "200", "70000.00", "C2371D5384E5E20306602046994BE6660ABDC5F215F26602ABB5B03FB61F43A679C8EEF60F3D9367B3C78A5F619063640C4DE389C12500C954A29898ED5643EE") {
		t.Fatal("an upper-case signature is refused")
	}
}

func TestNotificationSignatureRefusesAnyChange(t *testing.T) {
	c := New("sb-test-key", Sandbox)
	cases := map[string][4]string{
		"other order":  {"DOOH-0123456789abcdee", "200", "70000.00", vectorSignature},
		"other status": {"DOOH-0123456789abcdef", "201", "70000.00", vectorSignature},
		"other amount": {"DOOH-0123456789abcdef", "200", "70001.00", vectorSignature},
		"other key":    {"DOOH-0123456789abcdef", "200", "70000.00", "x"},
		"empty":        {"DOOH-0123456789abcdef", "200", "70000.00", ""},
		"no decimals":  {"DOOH-0123456789abcdef", "200", "70000", vectorSignature},
	}
	for name, v := range cases {
		if c.NotificationValid(v[0], v[1], v[2], v[3]) {
			t.Errorf("%s: accepted, want refused", name)
		}
	}
	// a client with another key refuses the same notification
	if New("sb-other-key", Sandbox).NotificationValid("DOOH-0123456789abcdef", "200", "70000.00", vectorSignature) {
		t.Error("a different server key accepted the signature")
	}
}
