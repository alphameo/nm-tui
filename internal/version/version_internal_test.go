package version

import "testing"

func TestResolveInjected(t *testing.T) {
	t.Parallel()

	const injected = "v0.3.3"
	got := Resolve(injected)
	if want := "0.3.3"; got != want {
		t.Errorf("Resolve(%q) = %q, want %q", injected, got, want)
	}
}

func TestResolveVersions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		buildVersion  string
		moduleVersion string
		want          string
	}{
		{
			name:          "injected wins over module version",
			buildVersion:  "0.4.0",
			moduleVersion: "v0.3.3",
			want:          "0.4.0",
		},
		{
			name:          "injected leading v trimmed",
			buildVersion:  "v0.4.0",
			moduleVersion: "",
			want:          "0.4.0",
		},
		{
			name:          "injected dev value kept",
			buildVersion:  defaultVersion,
			moduleVersion: "v0.3.3",
			want:          defaultVersion,
		},
		{
			name:          "module release leading v trimmed",
			buildVersion:  "",
			moduleVersion: "v0.3.3",
			want:          "0.3.3",
		},
		{
			name:          "module pseudo-version leading v trimmed",
			buildVersion:  "",
			moduleVersion: "v0.0.0-20260101000000-abcdef123456",
			want:          "0.0.0-20260101000000-abcdef123456",
		},
		{
			name:          "local build info returns default",
			buildVersion:  "",
			moduleVersion: develVersion,
			want:          defaultVersion,
		},
		{
			name:          "missing build info returns default",
			buildVersion:  "",
			moduleVersion: "",
			want:          defaultVersion,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := resolve(tt.buildVersion, tt.moduleVersion); got != tt.want {
				t.Errorf("resolve(%q, %q) = %q, want %q", tt.buildVersion, tt.moduleVersion, got, tt.want)
			}
		})
	}
}
