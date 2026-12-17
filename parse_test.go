package main

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    config
		wantErr bool
	}{
		{
			name: "flags after files",
			args: []string{"parts/a.jsonl", "--key", "id", "--time-field", "ts", "--out", "merged.jsonl"},
			want: config{files: []string{"parts/a.jsonl"}, keyField: "id", timeField: "ts", outPath: "merged.jsonl"},
		},
		{
			name: "equals form",
			args: []string{"--key=id", "--time-field=updated_at", "parts/a.jsonl"},
			want: config{files: []string{"parts/a.jsonl"}, keyField: "id", timeField: "updated_at"},
		},
		{
			name: "help",
			args: []string{"--help"},
			want: config{keyField: "id", timeField: "updated_at", help: true},
		},
		{
			name:    "missing value",
			args:    []string{"--key"},
			wantErr: true,
		},
		{
			name:    "empty key",
			args:    []string{"--key=", "parts/a.jsonl"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v want %+v", got, tt.want)
			}
		})
	}
}
