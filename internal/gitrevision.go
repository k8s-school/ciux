package internal

import "fmt"

type GitRevision struct {
	Tag     string
	Counter int
	Hash    string
	Dirty   bool
	Branch  string
}

func (rev *GitRevision) IsRelease() bool {
	if rev.Counter != 0 {
		return false
	} else if rev.Dirty {
		return false
	} else if rev.Branch != "master" && rev.Branch != "main" {
		return false
	}
	return true
}

// GetVersion returns the reference as 'git describe ' will do
// except that tag is the latest semver annotated tag
func (rev *GitRevision) GetVersion() string {
	var dirty string
	if rev.Dirty {
		dirty = "-dirty"
	}
	var counterHash string
	if rev.Counter != 0 {
		counterHash = fmt.Sprintf("-%d-g%s", rev.Counter, rev.Hash[0:7])
	}
	tag := rev.Tag
	var version string
	if rev.Tag == "" {
		version = rev.Hash[0:7]
	} else {
		version = fmt.Sprintf("%s%s%s", tag, counterHash, dirty)
	}
	return version
}

// UpgradeTag returns the next release candidate tag
func (rev *GitRevision) UpgradeTag() (string, error) {
	// Get the latest tag
	tag := rev.Tag
	if tag == "" {
		return "v0.0.1-rc0", nil
	}
	// Upgrade the tag
	semver := SemVerParse(tag)
	if semver == nil {
		return "", fmt.Errorf("invalid semver tag %s", tag)
	}
	rcId, err := semver.ParseReleaseCandidate()
	if err != nil {
		return "", fmt.Errorf("unable to parse release candidate: %v", err)
	}
	if rcId == -1 {
		semver.Patch++
		semver.Prerelease = []string{"rc0"}
		return semver.String(), nil
	} else {
		semver.Prerelease[0] = fmt.Sprintf("rc%d", rcId+1)
	}
	return semver.String(), nil
}

// ReleaseTag returns the next final release tag: the version of the latest
// release candidate, or the next patch if the latest tag is a release
func (rev *GitRevision) ReleaseTag() (string, error) {
	if rev.Tag == "" {
		return "v0.0.1", nil
	}
	semver := SemVerParse(rev.Tag)
	if semver == nil {
		return "", fmt.Errorf("invalid semver tag %s", rev.Tag)
	}
	rcId, err := semver.ParseReleaseCandidate()
	if err != nil {
		return "", fmt.Errorf("unable to parse release candidate: %v", err)
	}
	if rcId == -1 {
		semver.Patch++
	}
	semver.Prerelease = nil
	return semver.String(), nil
}
