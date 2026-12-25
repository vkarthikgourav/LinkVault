package auth

import "testing"

func TestPasswordHashing(t *testing.T) {
	password := "mysecret123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if err := CheckPassword(password, hash); err != nil {
		t.Fatal("Correct passwrod was rejected")
	}

	if err := CheckPassword("wrongpassword", hash); err == nil {
		t.Fatal("Wrong password was accepted")
	}
}
