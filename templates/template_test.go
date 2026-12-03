package templates_test

import (
	"testing"

	"github.com/edouard-lopez/github-funding/internal/funding"
	"github.com/edouard-lopez/github-funding/templates"
)

func TestFundingTemplate_isValid(t *testing.T) {
	if errs := funding.Validate(templates.Funding); len(errs) != 0 {
		t.Fatalf("template is invalid: %v", errs)
	}
}
