package cli_test

import (
	"strings"
	"testing"
)

func TestValidate_validFile(t *testing.T) {
	code, out, _ := run(t, nil, "validate", writeFile(t, "github: me\n"))
	if code != 0 || !strings.Contains(out, "✔ valid") {
		t.Fatalf("expected success, got code=%d out=%q", code, out)
	}
}

func TestValidate_invalidFileListsErrors(t *testing.T) {
	code, _, errOut := run(t, nil, "validate", writeFile(t, "gihub: me\n"))
	if code != 1 || !strings.Contains(errOut, `unknown key "gihub"`) {
		t.Fatalf("expected failure, got code=%d err=%q", code, errOut)
	}
}
