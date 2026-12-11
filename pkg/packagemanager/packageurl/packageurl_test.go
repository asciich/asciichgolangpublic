package packageurl

import "testing"

func Test_Validate(t *testing.T) {
	tests := []struct {
		name      string
		entry     string
		expectErr bool
	}{
		{"deb on github", "https://github.com/arduino/arduino-cli/releases/download/v1.6.0/arduino-cli_1.6.0-1_arm64.deb", false},
		{"pacman zst", "https://example.com/yay-12.3.5-1-x86_64.pkg.tar.zst", false},
		{"pacman uncompressed", "https://example.com/foo-1.0-1-any.pkg.tar", false},
		{"http is rejected", "http://example.com/foo_1.0-1_amd64.deb", true},
		{"ftp is rejected", "ftp://example.com/foo_1.0-1_amd64.deb", true},
		{"file is rejected", "file:///tmp/foo_1.0-1_amd64.deb", true},
		{"no host", "https:///foo_1.0-1_amd64.deb", true},
		{"credentials are rejected", "https://user:pw@example.com/foo_1.0-1_amd64.deb", true},
		{"no file", "https://example.com/", true},
		{"no path", "https://example.com", true},
		{"unsupported suffix", "https://example.com/foo.tar.gz", true},
		{"unsupported characters", "https://example.com/foo%20bar_1.0-1_amd64.deb", true},
		{"whitespace", "https://example.com/a b/foo_1.0-1_amd64.deb", true},
		{"file name starting with dash", "https://example.com/-foo_1.0-1_amd64.deb", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(t.Context(), tt.entry)
			if tt.expectErr && err == nil {
				t.Fatalf("expected an error for '%s' but got none", tt.entry)
			}
			if !tt.expectErr && err != nil {
				t.Fatalf("expected no error for '%s' but got: %v", tt.entry, err)
			}
		})
	}
}

func Test_FileName(t *testing.T) {
	got, err := FileName(t.Context(), "https://github.com/arduino/arduino-cli/releases/download/v1.6.0/arduino-cli_1.6.0-1_arm64.deb")
	if err != nil || got != "arduino-cli_1.6.0-1_arm64.deb" {
		t.Fatalf("unexpected result '%s' '%v'", got, err)
	}
}

func Test_IsURL_and_Split(t *testing.T) {
	if IsURL("curl") || !IsURL("https://example.com/foo_1.0-1_amd64.deb") {
		t.Fatal("unexpected IsURL result")
	}

	names, urls := Split([]string{"curl", "https://example.com/foo_1.0-1_amd64.deb", "git"})

	if len(names) != 2 || names[0] != "curl" || names[1] != "git" {
		t.Fatalf("unexpected names: %v", names)
	}

	if len(urls) != 1 || urls[0] != "https://example.com/foo_1.0-1_amd64.deb" {
		t.Fatalf("unexpected urls: %v", urls)
	}
}

func Test_ParseFileName(t *testing.T) {
	tests := []struct {
		name        string
		format      Format
		file        string
		wantName    string
		wantVersion string
		wantOk      bool
	}{
		{"deb", FormatDeb, "arduino-cli_1.6.0-1_arm64.deb", "arduino-cli", "1.6.0-1", true},
		{"deb without convention", FormatDeb, "latest.deb", "", "", false},
		{"deb with too many parts", FormatDeb, "a_b_c_d.deb", "", "", false},
		{"pacman", FormatPacman, "yay-12.3.5-1-x86_64.pkg.tar.zst", "yay", "12.3.5-1", true},
		{"pacman with dash in name", FormatPacman, "foo-bar-1.0-2-any.pkg.tar.xz", "foo-bar", "1.0-2", true},
		{"pacman uncompressed", FormatPacman, "foo-1.0-1-any.pkg.tar", "foo", "1.0-1", true},
		{"pacman without convention", FormatPacman, "foo.pkg.tar.zst", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, version, ok := ParseFileName(tt.format, tt.file)
			if ok != tt.wantOk || name != tt.wantName || version != tt.wantVersion {
				t.Fatalf("got ('%s', '%s', %v) but expected ('%s', '%s', %v)", name, version, ok, tt.wantName, tt.wantVersion, tt.wantOk)
			}
		})
	}
}

func Test_StripEpoch(t *testing.T) {
	if got := StripEpoch("1:2.0-1"); got != "2.0-1" {
		t.Fatalf("unexpected result '%s'", got)
	}

	if got := StripEpoch("2.0-1"); got != "2.0-1" {
		t.Fatalf("unexpected result '%s'", got)
	}
}

func Test_parseKeyValueLines(t *testing.T) {
	got := parseKeyValueLines("Package: foo\nVersion: 1:2.0-1\n")
	if got["Package"] != "foo" || got["Version"] != "1:2.0-1" {
		t.Fatalf("unexpected result: %v", got)
	}

	got = parseKeyValueLines("Name            : foo\nVersion         : 2.0-1\nDescription     : a: b\n")
	if got["Name"] != "foo" || got["Version"] != "2.0-1" || got["Description"] != "a: b" {
		t.Fatalf("unexpected result: %v", got)
	}
}

func Test_FormatOfFileName(t *testing.T) {
	if f, ok := FormatOfFileName("foo_1.0-1_amd64.deb"); !ok || f != FormatDeb {
		t.Fatalf("unexpected result '%s' '%v'", f, ok)
	}

	if f, ok := FormatOfFileName("foo-1.0-1-any.pkg.tar.zst"); !ok || f != FormatPacman {
		t.Fatalf("unexpected result '%s' '%v'", f, ok)
	}

	if _, ok := FormatOfFileName("foo.zip"); ok {
		t.Fatal("expected false for .zip")
	}
}
