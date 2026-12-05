// Package version holds रत्न's release number.
//
// Releases follow semantic versioning (https://semver.org). While the major
// number is 0, the language may still change between minor versions.
//
// A release build sets the value from its git tag:
//
//	go build -ldflags "-X ratna/internal/version.Version=0.1.0" ./cmd/ratna
package version

import "ratna/internal/nepali"

// Version is the release number, without the leading "v".
// Keep it equal to the latest tag; CHANGELOG.md lists what each one contains.
var Version = "0.1.0"

// Nepali is the version written in Nepali digits, for example "०.१.०".
func Nepali() string { return nepali.Digits(Version) }
