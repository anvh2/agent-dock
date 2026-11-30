package execution

import (
	"context"
	"strings"
	"testing"
)

func TestDeniedOperation(t *testing.T) {
	service := New(t.TempDir())
	if _, err := service.Run(context.Background(), "sh"); err == nil {
		t.Fatal("expected denied operation")
	}
}

func TestOutputLimit(t *testing.T) {
	output := &limitedOutput{}
	input := strings.Repeat("x", outputLimit+1)
	n, err := output.Write([]byte(input))
	if err != nil || n != len(input) || output.buf.Len() != outputLimit || !output.truncated {
		t.Fatal("output limit not enforced")
	}
}
