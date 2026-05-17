package version

import "testing"

func TestIsDevBuild(t *testing.T) {
	tests := map[string]struct {
		version string
		want    bool
	}{
		"dev build":     {version: "dev", want: true},
		"release build": {version: "1.0.0", want: false},
		"pre-release":   {version: "1.0.0-rc1", want: false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			orig := Version
			defer func() { Version = orig }()

			Version = tt.version
			if got := IsDevBuild(); got != tt.want {
				t.Errorf("IsDevBuild() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultValues(t *testing.T) {
	if Version != "dev" {
		t.Errorf("default Version = %q, want %q", Version, "dev")
	}
	if Commit != "unknown" {
		t.Errorf("default Commit = %q, want %q", Commit, "unknown")
	}
	if BuildDate != "unknown" {
		t.Errorf("default BuildDate = %q, want %q", BuildDate, "unknown")
	}
}

func TestDisplayVersion(t *testing.T) {
	tests := map[string]struct {
		rawVersion    string
		moduleVersion string
		want          string
	}{
		"ldflags release wins":         {rawVersion: "v1.2.3", moduleVersion: "v9.9.9", want: "v1.2.3"},
		"go install release fallback":  {rawVersion: "dev", moduleVersion: "v1.2.3", want: "v1.2.3"},
		"dev without module version":   {rawVersion: "dev", moduleVersion: "", want: "dev"},
		"empty without module version": {rawVersion: "", moduleVersion: "", want: ""},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := displayVersion(tt.rawVersion, tt.moduleVersion); got != tt.want {
				t.Errorf("displayVersion(%q, %q) = %q, want %q", tt.rawVersion, tt.moduleVersion, got, tt.want)
			}
		})
	}
}
