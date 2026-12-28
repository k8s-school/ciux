package internal

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// SemVer ...
type SemVer struct {
	Prefix        string
	Major         int
	Minor         int
	Patch         int
	Prerelease    []string
	BuildMetadata []string
}

// Equal ...
func (v SemVer) Equal(v2 SemVer) bool {
	return true &&
		v.Prefix == v2.Prefix &&
		v.Major == v2.Major &&
		v.Minor == v2.Minor &&
		v.Patch == v2.Patch &&
		equalStringSlice(v.Prerelease, v2.Prerelease) &&
		equalStringSlice(v.BuildMetadata, v2.BuildMetadata)
}

// Less returns true if v is an older version than v2: a release is newer than
// its release candidates, which are ordered by number
func (v SemVer) Less(v2 SemVer) bool {
	if v.Major != v2.Major {
		return v.Major < v2.Major
	}
	if v.Minor != v2.Minor {
		return v.Minor < v2.Minor
	}
	if v.Patch != v2.Patch {
		return v.Patch < v2.Patch
	}
	if len(v.Prerelease) == 0 || len(v2.Prerelease) == 0 {
		return len(v.Prerelease) > 0 && len(v2.Prerelease) == 0
	}
	rc, err := v.ParseReleaseCandidate()
	rc2, err2 := v2.ParseReleaseCandidate()
	if err == nil && err2 == nil {
		return rc < rc2
	}
	return strings.Join(v.Prerelease, ".") < strings.Join(v2.Prerelease, ".")
}

// String ...
func (v SemVer) String() string {
	str := fmt.Sprintf("%s%d.%d.%d", v.Prefix, v.Major, v.Minor, v.Patch)
	if len(v.Prerelease) > 0 {
		str = str + "-" + strings.Join(v.Prerelease, ".")
	}
	if len(v.BuildMetadata) > 0 {
		str = str + "+" + strings.Join(v.BuildMetadata, ".")
	}
	return str
}

func (v SemVer) ParseReleaseCandidate() (int, error) {

	if len(v.Prerelease) == 0 {
		return -1, nil
	}

	var rcRegexp = regexp.MustCompile(`^rc(\d+)$`)
	match := rcRegexp.FindStringSubmatch(v.Prerelease[0])
	if len(match) == 0 {
		return -2, fmt.Errorf("invalid release candidate prefix")
	}

	rcNum, err := strconv.Atoi(match[1])
	if err != nil {
		return -2, err
	}
	return rcNum, nil
}

var semVerRegexp = regexp.MustCompile(`^([A-Za-z]+)?(\d+)\.(\d+)\.(\d+)(?:-((?:[0-9A-Za-z-]+)(?:\.[0-9A-Za-z-]+)*))?(?:\+((?:[0-9A-Za-z-]+)(?:\.[0-9A-Za-z-]+)*))?$`)

// SemVerParse ...
func SemVerParse(str string) *SemVer {
	match := semVerRegexp.FindStringSubmatch(str)
	if len(match) == 0 {
		return nil
	}

	prefix := match[1]
	major, _ := strconv.Atoi(match[2])
	minor, _ := strconv.Atoi(match[3])
	patch, _ := strconv.Atoi(match[4])
	prerelease := stringToSlice(match[5], ".")
	buildMetadata := stringToSlice(match[6], ".")

	return &SemVer{
		Prefix:        prefix,
		Major:         major,
		Minor:         minor,
		Patch:         patch,
		Prerelease:    prerelease,
		BuildMetadata: buildMetadata,
	}
}

func stringToSlice(s string, sep string) []string {
	temp := strings.Split(s, sep)
	if temp[0] == "" {
		return []string(nil)
	}
	return temp
}

func equalStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
