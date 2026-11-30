package policy

import "testing"

func TestCommandPolicy(t *testing.T) {
	for _, command := range []Command{CommandGitStatus, CommandGitDiff} {
		if _, err := command.Arguments(); err != nil {
			t.Fatal(err)
		}
	}
	for _, command := range []Command{"", "sh", "git push", "go test"} {
		if _, err := command.Arguments(); err == nil {
			t.Fatalf("unexpected permission: %q", command)
		}
	}
}
