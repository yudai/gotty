package homedir

import (
	"os"
	"testing"
)

func TestExpand(t *testing.T) {
	origHome, hadHome := os.LookupEnv("HOME")
	if err := os.Setenv("HOME", "/home/testuser"); err != nil {
		t.Fatalf("failed to set HOME: %v", err)
	}
	defer func() {
		if hadHome {
			os.Setenv("HOME", origHome)
		} else {
			os.Unsetenv("HOME")
		}
	}()

	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "single char", in: "a", want: "a"},
		{name: "slash", in: "/", want: "/"},
		{name: "tilde only", in: "~", want: "~"},
		{name: "tilde slash", in: "~/", want: "/home/testuser/"},
		{name: "tilde file", in: "~/.gotty", want: "/home/testuser/.gotty"},
		{name: "absolute path", in: "/etc/gotty", want: "/etc/gotty"},
		{name: "relative path", in: "config.hcl", want: "config.hcl"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Expand(tc.in); got != tc.want {
				t.Errorf("Expand(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
