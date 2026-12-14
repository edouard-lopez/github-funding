package ghcli_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/edouard-lopez/github-funding/internal/ghcli"
)

// queryRunner answers GraphQL calls by the first answer whose key the query contains.
type queryRunner struct {
	answers map[string]string
	calls   [][]string
}

func (q *queryRunner) run(args ...string) ([]byte, error) {
	q.calls = append(q.calls, args)
	query := ""
	for _, arg := range args {
		if strings.HasPrefix(arg, "query=") {
			query = arg
		}
	}
	for key, answer := range q.answers {
		if strings.Contains(query, key) {
			return []byte(answer), nil
		}
	}
	return nil, errors.New("unexpected call: " + strings.Join(args, " "))
}

func TestSponsorships_readsEveryRepositoryInOneQuery(t *testing.T) {
	runner := &queryRunner{answers: map[string]string{"hasSponsorshipsEnabled": `{"data": {
		"r0": {"hasSponsorshipsEnabled": true},
		"r1": {"hasSponsorshipsEnabled": false}
	}}`}}

	enabled, err := ghcli.New(runner.run).Sponsorships("me", []string{"on", "off"})

	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]bool{"on": true, "off": false}; !reflect.DeepEqual(enabled, want) {
		t.Fatalf("expected %v, got %v", want, enabled)
	}
	if len(runner.calls) != 1 {
		t.Fatalf("expected one call, got %d", len(runner.calls))
	}
	for _, want := range []string{"owner=me", "r0=on", "r1=off"} {
		if !hasArg(runner.calls[0], want) {
			t.Errorf("missing variable %s in %v", want, runner.calls[0])
		}
	}
}

func TestSponsorships_reportsGraphQLErrors(t *testing.T) {
	runner := &queryRunner{answers: map[string]string{"hasSponsorshipsEnabled": `{"data": null, "errors": [{"message": "rate limited"}]}`}}

	_, err := ghcli.New(runner.run).Sponsorships("me", []string{"a"})

	if err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("expected the GraphQL error, got %v", err)
	}
}

func TestSetSponsorships_updatesTheRepositoryByItsID(t *testing.T) {
	runner := &queryRunner{answers: map[string]string{
		"repository(owner": `{"data": {"repository": {"id": "R_kgDO123"}}}`,
		"updateRepository": `{"data": {"updateRepository": {"repository": {"hasSponsorshipsEnabled": true}}}}`,
	}}

	if err := ghcli.New(runner.run).SetSponsorships("me", "off", true); err != nil {
		t.Fatal(err)
	}

	mutation := runner.calls[len(runner.calls)-1]
	if !hasArg(mutation, "id=R_kgDO123") || !hasArg(mutation, "enabled=true") {
		t.Errorf("mutation must target the repository id and turn it on: %v", mutation)
	}
}

func TestSetSponsorships_turnsTheButtonOff(t *testing.T) {
	runner := &queryRunner{answers: map[string]string{
		"repository(owner": `{"data": {"repository": {"id": "R_1"}}}`,
		"updateRepository": `{"data": {"updateRepository": {"repository": {"hasSponsorshipsEnabled": false}}}}`,
	}}

	if err := ghcli.New(runner.run).SetSponsorships("me", "on", false); err != nil {
		t.Fatal(err)
	}

	mutation := runner.calls[len(runner.calls)-1]
	if !hasArg(mutation, "enabled=false") {
		t.Errorf("mutation must turn it off: %v", mutation)
	}
}

func TestSetSponsorships_reportsGraphQLErrors(t *testing.T) {
	runner := &queryRunner{answers: map[string]string{
		"repository(owner": `{"data": {"repository": {"id": "R_1"}}}`,
		"updateRepository": `{"data": {"updateRepository": null}, "errors": [{"message": "Resource not accessible by integration"}]}`,
	}}

	err := ghcli.New(runner.run).SetSponsorships("me", "off", true)

	if err == nil || !strings.Contains(err.Error(), "Resource not accessible") {
		t.Fatalf("expected the GraphQL error, got %v", err)
	}
}
