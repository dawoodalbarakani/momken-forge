package identity

import "testing"

func TestHashPasswordUsesUniqueSaltsAndVerifies(t *testing.T) {
	first, err := HashPassword("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	second, err := HashPassword("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	if first == second { t.Fatal("password hashes must use independent random salts") }
	ok, err := VerifyPassword(first, "correct horse battery staple")
	if err != nil || !ok { t.Fatalf("expected password to verify, got ok=%v err=%v", ok, err) }
	ok, err = VerifyPassword(first, "wrong password value")
	if err != nil || ok { t.Fatalf("expected wrong password to fail, got ok=%v err=%v", ok, err) }
}

func TestVerifyPasswordRejectsUnsafeParameters(t *testing.T) {
	_, err := VerifyPassword("argon2id$v=19$m=4294967295,t=3,p=2$YWJjZGVmZ2hpamtsbW5vcA$YWJjZGVmZ2hpamtsbW5vcA", "irrelevant")
	if err == nil { t.Fatal("expected malformed or excessive parameters to be rejected") }
}

func TestHashPasswordRejectsShortPassword(t *testing.T) {
	if _, err := HashPassword("short"); err == nil { t.Fatal("expected short password to be rejected") }
}
