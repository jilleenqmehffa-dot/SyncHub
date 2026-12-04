package identity

import "testing"

func TestPasswordAndToken(t *testing.T) {
	hash, err := HashPassword("correct-password")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, "correct-password") || VerifyPassword(hash, "wrong-password") || VerifyPassword("invalid", "correct-password") {
		t.Fatal("password verification failed")
	}
	token, digest, err := Token()
	if err != nil {
		t.Fatal(err)
	}
	if token == digest || TokenHash(token) != digest || TokenHash("other") == digest {
		t.Fatal("token digest mismatch")
	}
}
