package plan_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/plan"
)

func TestSponsorships_previewAndRun(t *testing.T) {
	actions := plan.Sponsorships("me", []string{"off"})
	var preview, run bytes.Buffer
	changer := &fakeChanger{}

	plan.Preview(actions, plan.Output{Writer: &preview})
	if err := plan.Run(changer, actions, plan.Output{Writer: &run}); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(preview.String(), "[dry-run] would turn on the Sponsor button of me/off") {
		t.Errorf("unexpected preview:\n%s", preview.String())
	}
	if got := strings.Join(changer.calls, ","); got != "sponsor me/off" {
		t.Errorf("unexpected calls %s", got)
	}
	if !strings.Contains(run.String(), "✔ turned on the Sponsor button of me/off") {
		t.Errorf("unexpected output:\n%s", run.String())
	}
}
