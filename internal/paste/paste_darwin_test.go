package paste

import "testing"

func TestTerminalText(t *testing.T) {
	if got := singleLine("Проверь\r\nAPI\tв Ghostty\x1b\x00\u2028\u2029"); got != "Проверь  API в Ghostty    " {
		t.Fatalf("%q", got)
	}
}
func TestNoDestination(t *testing.T) {
	target := &Target{}
	for _, err := range []error{target.Text("test"), target.Type("test"), target.Erase(1)} {
		if err != ErrFocus {
			t.Fatal(err)
		}
	}
}
