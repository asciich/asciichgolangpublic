package packagemanagergeneric

import "testing"

const (
	testDebURL    = "https://example.com/foo_1.0-1_amd64.deb"
	testPacmanURL = "https://example.com/foo-1.0-1-any.pkg.tar.zst"
)

func Test_validateURLs(t *testing.T) {
	tests := []struct {
		name      string
		manager   PackageManagerType
		urls      []string
		expectErr bool
	}{
		{"no urls", PackageManagerAptGet, nil, false},
		{"deb on apt-get", PackageManagerAptGet, []string{testDebURL}, false},
		{"pacman file on apt-get", PackageManagerAptGet, []string{testPacmanURL}, true},
		{"pacman file on pacman", PackageManagerPacman, []string{testPacmanURL}, false},
		{"pacman file on yay", PackageManagerYay, []string{testPacmanURL}, false},
		{"deb on yay", PackageManagerYay, []string{testDebURL}, true},
		{"http url", PackageManagerAptGet, []string{"http://example.com/foo_1.0-1_amd64.deb"}, true},
		{"unknown manager", PackageManagerUnknown, []string{testDebURL}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &PackageManagerGeneric{packageType: tt.manager}

			err := p.validateURLs(t.Context(), tt.urls)
			if tt.expectErr && err == nil {
				t.Fatal("expected an error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Fatalf("expected no error but got: %v", err)
			}
		})
	}
}

func Test_rejectURLs(t *testing.T) {
	if err := rejectURLs("curl", "git"); err != nil {
		t.Fatalf("expected no error but got: %v", err)
	}

	if err := rejectURLs("curl", testDebURL); err == nil {
		t.Fatal("expected an error for a URL")
	}
}
