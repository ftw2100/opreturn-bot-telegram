package telegram

import "testing"

func Test_smartUnquote(t *testing.T) {
  cases := []struct{ in, out string }{
    {`"hello"`, "hello"},
    {`'hi'`, "hi"},
    {"plain", "plain"},
  }
  for _, c := range cases {
    if got := smartUnquote(c.in); got != c.out {
      t.Fatalf("smartUnquote(%q)=%q want %q", c.in, got, c.out)
    }
  }
}

