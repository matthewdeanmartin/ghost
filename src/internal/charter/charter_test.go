package charter

import "testing"

func TestAmend(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"new section", "# Who I am\nme\n", "# Who I am\nme\n\n## What I have learned\n\n- C: fills in autumn.\n"},
		{"last section", "# Who I am\n\n## What I have learned\n\n- one\n\n", "# Who I am\n\n## What I have learned\n\n- one\n- C: fills in autumn.\n"},
		{"middle section", "# A\n## What I have learned\n- one\n\n## Later\nx\n", "# A\n## What I have learned\n- one\n- C: fills in autumn.\n\n## Later\nx\n"},
	} {
		got, err := Amend(c.in, "  C: fills\nin autumn. ")
		if err != nil || got != c.want {
			t.Errorf("%s: %q, %v\nwant %q", c.name, got, err, c.want)
		}
	}
	for _, bad := range []string{"", "# Who I am now", string(make([]byte, MaxAddition+1))} {
		if _, err := Amend("x", bad); err == nil {
			t.Errorf("accepted %q", bad[:min(len(bad), 20)])
		}
	}
}
