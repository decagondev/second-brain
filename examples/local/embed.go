// Package local is the synthetic company make local seeds (SB-9203). A real cell loads its
// documents as the sample space when an operator asks for one (sb-onboarding(7), The sample
// space; SB-9503). Every name, number and place in it is made up.
package local

import "embed"

// Share is the company's documents, without their .acl files.
//
//go:embed share
var Share embed.FS
