package main

import "testing"

func TestValidatePort(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"3000", 3000, false},
		{"1", 1, false},
		{"65535", 65535, false},
		{"0", 0, true},
		{"65536", 0, true},
		{"abc", 0, true},
		{"", 0, true},
	}
	for _, tc := range tests {
		got, err := validatePort(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("validatePort(%q) error = %v, wantErr %v", tc.in, err, tc.wantErr)
		}
		if got != tc.want {
			t.Errorf("validatePort(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestParseArgsValid(t *testing.T) {
	tests := []struct {
		args []string
		want config
	}{
		{[]string{"3000"}, config{port: 3000}},
		{[]string{"--dry-run", "8080"}, config{port: 8080, dryRun: true}},
		{[]string{"8080", "--dry-run"}, config{port: 8080, dryRun: true}},
	}
	for _, tc := range tests {
		got, err := parseArgs(tc.args)
		if err != nil {
			t.Errorf("parseArgs(%v) unexpected error: %v", tc.args, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseArgs(%v) = %+v, want %+v", tc.args, got, tc.want)
		}
	}
}

func TestParseArgsInvalid(t *testing.T) {
	tests := [][]string{
		{},
		{"--dry-run"},
		{"3000", "4000"},
		{"--force", "3000"},
		{"99999"},
		{"abc"},
	}
	for _, args := range tests {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("parseArgs(%v) expected error, got nil", args)
		}
	}
}