package hostreconciler

import (
	"context"
	"os"
	"testing"
)

func Test_validatePackagesInstall(t *testing.T) {
	tests := []struct {
		name      string
		install   []string
		expectErr bool
	}{
		{name: "nil list is valid", install: nil, expectErr: false},
		{name: "empty list is valid", install: []string{}, expectErr: false},
		{name: "single package", install: []string{"curl"}, expectErr: false},
		{name: "multiple packages", install: []string{"curl", "htop", "git"}, expectErr: false},
		{name: "package with dot, plus and underscore", install: []string{"libstdc++6", "python3.11", "foo_bar"}, expectErr: false},
		{name: "empty entry", install: []string{"curl", ""}, expectErr: true},
		{name: "whitespace only entry", install: []string{"   "}, expectErr: true},
		{name: "name with space", install: []string{"curl htop"}, expectErr: true},
		{name: "name with tab", install: []string{"curl\thtop"}, expectErr: true},
		{name: "name with newline", install: []string{"curl\nhtop"}, expectErr: true},
		{name: "name starting with dash", install: []string{"-y"}, expectErr: true},
		{name: "name starting with double dash", install: []string{"--force"}, expectErr: true},
		{name: "duplicate", install: []string{"curl", "htop", "curl"}, expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePackagesInstall(t.Context(), tt.install)
			if tt.expectErr && err == nil {
				t.Fatalf("expected an error for %v but got none", tt.install)
			}
			if !tt.expectErr && err != nil {
				t.Fatalf("expected no error for %v but got: %v", tt.install, err)
			}
		})
	}
}

func Test_PackagesConfig_hasActions(t *testing.T) {
	tests := []struct {
		name     string
		config   PackagesConfig
		expected bool
	}{
		{name: "zero value", config: PackagesConfig{}, expected: false},
		{name: "empty install", config: PackagesConfig{System: SystemPackagesConfig{Install: []string{}}}, expected: false},
		{name: "one package", config: PackagesConfig{System: SystemPackagesConfig{Install: []string{"curl"}}}, expected: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.config.hasActions(); got != tt.expected {
				t.Fatalf("expected '%v' but got '%v'", tt.expected, got)
			}
		})
	}
}

func Test_checkPackagesPrivileges(t *testing.T) {
	ctx := context.Background()

	t.Run("nil config is rejected", func(t *testing.T) {
		if err := checkPackagesPrivileges(ctx, nil); err == nil {
			t.Fatal("expected an error for a nil config")
		}
	})

	t.Run("no packages needs no root", func(t *testing.T) {
		if err := checkPackagesPrivileges(ctx, &PackagesConfig{}); err != nil {
			t.Fatalf("expected no error but got: %v", err)
		}
	})

	t.Run("packages need root", func(t *testing.T) {
		config := &PackagesConfig{System: SystemPackagesConfig{Install: []string{"curl"}}}

		err := checkPackagesPrivileges(ctx, config)

		if os.Geteuid() == 0 {
			if err != nil {
				t.Fatalf("running as root, expected no error but got: %v", err)
			}
		} else if err == nil {
			t.Fatal("running as non-root, expected an error but got none")
		}
	})
}

func Test_reconcilePackages_NothingToDo(t *testing.T) {
	ctx := context.Background()

	t.Run("nil config is rejected", func(t *testing.T) {
		if err := reconcilePackages(ctx, nil); err == nil {
			t.Fatal("expected an error for a nil config")
		}
	})

	t.Run("no packages changes nothing and needs no root", func(t *testing.T) {
		if err := reconcilePackages(ctx, &PackagesConfig{}); err != nil {
			t.Fatalf("expected no error but got: %v", err)
		}
	})
}
