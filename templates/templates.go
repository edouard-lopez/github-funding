// Package templates ships the default FUNDING.yml applied to every owner.
package templates

import _ "embed"

// Funding is the default FUNDING.yml, derived from pure-fish/pure.
//
//go:embed FUNDING.yml
var Funding []byte
