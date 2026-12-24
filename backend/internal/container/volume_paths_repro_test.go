//go:build volumerepro

package container

import (
	"testing"

	mobyContainer "github.com/moby/moby/api/types/container"
	mobyMount "github.com/moby/moby/api/types/mount"
)

// A volume explicitly removed by an edit must not be retained as an image volume.
// Run with -tags volumerepro until the drive-letter case is fixed.
func TestRemovedVolumeDestination(t *testing.T) {
	for _, tc := range []struct {
		name        string
		destination string
		bind        string
	}{
		{name: "Linux short", destination: "/app", bind: "data:/app:ro"},
		{name: "Windows short", destination: `C:\AppData`, bind: `data:C:\AppData:ro`},
		{name: "Windows structured", destination: `C:\AppData`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var original mobyContainer.HostConfig
			if tc.bind != "" {
				original.Binds = []string{tc.bind}
			} else {
				original.Mounts = []mobyMount.Mount{{Type: mobyMount.TypeVolume, Source: "data", Target: tc.destination, ReadOnly: true}}
			}
			inspected := []mobyContainer.MountPoint{{Type: mobyMount.TypeVolume, Name: "data", Destination: tc.destination}}
			retained := retainedVolumeMountPoints(original, mobyContainer.HostConfig{}, inspected)
			if len(retained) != 0 {
				t.Errorf("removed volume at %q still retained (count = %d)", tc.destination, len(retained))
			}
		})
	}
}
