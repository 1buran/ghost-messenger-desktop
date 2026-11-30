package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestStoragePathProfile(t *testing.T) {
	home := filepath.Join("home", "buran")
	got := storagePath(home, "test")
	want := filepath.Join(home, ".ghost-messenger-test")
	if got != want {
		t.Fatalf("storagePath() = %q, want %q", got, want)
	}
}

func TestStoragePathProfileOverridesEnv(t *testing.T) {
	t.Setenv(storagePathEnv, ".ghost-messenger2")
	home := filepath.Join("home", "buran")
	got := storagePath(home, "test")
	want := filepath.Join(home, ".ghost-messenger-test")
	if got != want {
		t.Fatalf("storagePath() = %q, want %q", got, want)
	}
}

func TestInstanceID(t *testing.T) {
	defaultPath := filepath.Join("home", "buran", ".ghost-messenger")
	if got := instanceID(defaultPath, defaultPath); got != appID {
		t.Fatalf("instanceID(default) = %q, want %q", got, appID)
	}

	first := instanceID(filepath.Join("home", "buran", ".ghost-messenger-test"), defaultPath)
	second := instanceID(filepath.Join("home", "buran", ".ghost-messenger2"), defaultPath)
	if first == appID {
		t.Fatal("instanceID(custom) returned the application ID")
	}
	if first == second {
		t.Fatalf("instanceID() returned the same ID %q for different paths", first)
	}
}

func TestValidateProfile(t *testing.T) {
	tests := []struct {
		profile string
		wantErr bool
	}{
		{profile: "test"},
		{profile: "Test_2"},
		{profile: "2test"},
		{profile: ""},
		{profile: "../test", wantErr: true},
		{profile: "a/b", wantErr: true},
		{profile: "a b", wantErr: true},
		{profile: "тест", wantErr: true},
		{profile: strings.Repeat("a", maxProfileSuffix+1), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.profile, func(t *testing.T) {
			err := validateProfile(tt.profile)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateProfile(%q) error = %v, wantErr %v", tt.profile, err, tt.wantErr)
			}
		})
	}
}
