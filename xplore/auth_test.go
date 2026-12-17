package xplore

import "testing"

func TestPasswordHash(t *testing.T) {
	// md5("abc") = 900150983cd2 4fb0d6963f7d ...
	if got := PasswordHash("abc"); got != "dfb1860e03af" {
		t.Fatal(got)
	}
}
