package internal

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSemVerString(t *testing.T) {
	assert := assert.New(t)
	test := func(input SemVer, expected string) {
		actual := input.String()
		assert.Equal(expected, actual)
	}

	test(SemVer{}, "0.0.0")
	test(SemVer{Prefix: "v"}, "v0.0.0")
	test(SemVer{Major: 1, Minor: 2, Patch: 3}, "1.2.3")
	test(SemVer{Prerelease: []string{"rc", "1"}}, "0.0.0-rc.1")
	test(SemVer{Prerelease: []string{"alpha-version", "1"}}, "0.0.0-alpha-version.1")
	test(SemVer{BuildMetadata: []string{"foo", "bar"}}, "0.0.0+foo.bar")
	test(SemVer{Prefix: "v", Major: 1, Minor: 2, Patch: 3, Prerelease: []string{"rc", "1"}, BuildMetadata: []string{"foo", "bar"}}, "v1.2.3-rc.1+foo.bar")
}

func TestSemVerParse(t *testing.T) {
	assert := assert.New(t)
	test := func(input string, expected *SemVer) {
		actual := SemVerParse(input)
		assert.Equal(expected, actual)
	}

	test("0.0.0", &SemVer{})
	test("v0.0.0", &SemVer{Prefix: "v"})
	test("1.2.3", &SemVer{Major: 1, Minor: 2, Patch: 3})
	test("0.0.0-rc.1", &SemVer{Prerelease: []string{"rc", "1"}})
	test("0.0.0-rc2", &SemVer{Prerelease: []string{"rc2"}})
	test("0.0.0-alpha-version.1", &SemVer{Prerelease: []string{"alpha-version", "1"}})
	test("0.0.0+foo.bar", &SemVer{BuildMetadata: []string{"foo", "bar"}})
	test("v1.2.3-rc.1+foo.bar", &SemVer{Prefix: "v", Major: 1, Minor: 2, Patch: 3, Prerelease: []string{"rc", "1"}, BuildMetadata: []string{"foo", "bar"}})
	test("invalid", nil)
}

func TestSemVerEqual(t *testing.T) {
	assert := assert.New(t)
	test := func(a SemVer, b SemVer, expected bool) {
		actual := a.Equal(b)
		assert.Equal(expected, actual)
	}

	test(SemVer{}, SemVer{}, true)
	test(SemVer{Major: 1}, SemVer{Major: 2}, false)
	test(SemVer{Minor: 1}, SemVer{Minor: 2}, false)
	test(SemVer{Patch: 1}, SemVer{Patch: 2}, false)
	test(SemVer{Prerelease: []string{"foo"}}, SemVer{Prerelease: []string{"foo"}}, true)
	test(SemVer{Prerelease: []string{"foo"}}, SemVer{Prerelease: []string{"bar"}}, false)
	test(SemVer{Prerelease: []string{"foo"}}, SemVer{}, false)
	test(SemVer{}, SemVer{Prerelease: []string{"bar"}}, false)
	test(SemVer{BuildMetadata: []string{"foo"}}, SemVer{BuildMetadata: []string{"foo"}}, true)
	test(SemVer{BuildMetadata: []string{"foo"}}, SemVer{BuildMetadata: []string{"bar"}}, false)
	test(SemVer{BuildMetadata: []string{"foo"}}, SemVer{}, false)
	test(SemVer{}, SemVer{BuildMetadata: []string{"bar"}}, false)
}

func TestSemVerGetReleaseCandidateNum(t *testing.T) {
	assert := assert.New(t)
	test := func(input SemVer, expected int, expectedErr error) {
		actual, err := input.ParseReleaseCandidate()
		assert.Equal(expected, actual)
		assert.Equal(expectedErr, err)
	}

	// Test cases for release candidate prefix "rc"
	test(SemVer{Prerelease: []string{"rc1"}}, 1, nil)
	test(SemVer{Prerelease: []string{"rc2"}}, 2, nil)
	test(SemVer{Prerelease: []string{"rc10"}}, 10, nil)

	// Test case for invalid release candidate prefix
	test(SemVer{Prerelease: []string{"invalid"}}, -2, fmt.Errorf("invalid release candidate prefix"))

	// Test case for empty prerelease slice
	test(SemVer{}, -1, nil)
}

func TestSemVerLess(t *testing.T) {
	// From the lowest to the highest
	tags := []string{"v0.9.9", "v1.0.0-beta", "v1.0.0-rc2", "v1.0.0-rc10", "v1.0.0", "v1.0.1-rc0", "v1.0.10", "v1.1.0", "v2.0.0"}
	for i, a := range tags {
		for j, b := range tags {
			assert.Equal(t, i < j, SemVerParse(a).Less(*SemVerParse(b)), "%s < %s", a, b)
		}
	}
}
