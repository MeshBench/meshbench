package session

import "testing"

// Firmware that prints "->" on the companion's port left the session deaf.
func TestCompanionAnswersAfterConsoleTextWithAnArrow(t *testing.T) {
	c := &compSession{}
	for _, b := range []string{"[RNG] self test -", "> FAIL\r\n", ">\x01", "\x00\x00"} {
		if _, err := c.Write([]byte(b)); err != nil {
			t.Fatal(err)
		}
	}
	if !c.Answered() {
		t.Fatal("the frame after the console text was not read")
	}
}
