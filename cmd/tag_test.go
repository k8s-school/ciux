package cmd

import (
	"testing"

	"github.com/k8s-school/ciux/internal"
	"github.com/stretchr/testify/require"
)

func TestCheckTaggable(t *testing.T) {
	tests := []struct {
		name    string
		rev     internal.GitRevision
		release bool
		wantErr bool
	}{
		{"rc_on_new_commit", internal.GitRevision{Tag: "v1.0.0-rc0", Counter: 1}, false, false},
		{"rc_on_rc", internal.GitRevision{Tag: "v1.0.0-rc0"}, false, true},
		{"rc_on_release", internal.GitRevision{Tag: "v1.0.0"}, false, true},
		{"release_on_new_commit", internal.GitRevision{Tag: "v1.0.0", Counter: 1}, true, false},
		{"release_on_rc", internal.GitRevision{Tag: "v1.0.0-rc0"}, true, false},
		{"release_on_release", internal.GitRevision{Tag: "v1.0.0"}, true, true},
		{"release_dirty", internal.GitRevision{Tag: "v1.0.0-rc0", Dirty: true}, true, true},
		{"release_no_tag", internal.GitRevision{}, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.wantErr, checkTaggable(&tt.rev, tt.release) != nil)
		})
	}
}
