package main

import (
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestMergeReaders(t *testing.T) {
	tests := []struct {
		name    string
		inputs  []string
		opts    mergeOptions
		want    []string
		wantErr bool
	}{
		{
			name: "numeric newest wins",
			inputs: []string{
				`{"id":"a","updated_at":1,"value":"old"}`,
				`{"id":"a","updated_at":2,"value":"new"}`,
				`{"id":"b","updated_at":1,"value":"only"}`,
			},
			opts: mergeOptions{KeyField: "id", TimeField: "updated_at"},
			want: []string{`{"id":"a","updated_at":2,"value":"new"}`, `{"id":"b","updated_at":1,"value":"only"}`},
		},
		{
			name: "rfc3339 newest wins",
			inputs: []string{
				`{"id":"a","updated_at":"2024-01-01T00:00:00Z","value":"old"}`,
				`{"id":"a","updated_at":"2024-02-01T00:00:00Z","value":"new"}`,
			},
			opts: mergeOptions{KeyField: "id", TimeField: "updated_at"},
			want: []string{`{"id":"a","updated_at":"2024-02-01T00:00:00Z","value":"new"}`},
		},
		{
			name: "later line wins without timestamp",
			inputs: []string{
				`{"id":"a","value":"old"}`,
				`{"id":"a","value":"new"}`,
			},
			opts: mergeOptions{KeyField: "id", TimeField: "updated_at"},
			want: []string{`{"id":"a","value":"new"}`},
		},
		{
			name: "output sorted by key",
			inputs: []string{
				`{"id":"b","updated_at":1}`,
				`{"id":"a","updated_at":1}`,
				`{"id":"c","updated_at":1}`,
			},
			opts: mergeOptions{KeyField: "id", TimeField: "updated_at"},
			want: []string{`{"id":"a","updated_at":1}`, `{"id":"b","updated_at":1}`, `{"id":"c","updated_at":1}`},
		},
		{
			name:    "missing key fails",
			inputs:  []string{`{"value":"x"}`},
			opts:    mergeOptions{KeyField: "id", TimeField: "updated_at"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			readers := make([]io.Reader, len(tt.inputs))
			for i, input := range tt.inputs {
				readers[i] = strings.NewReader(input)
			}
			got, err := mergeReaders(readers, tt.opts)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			gotJSON := make([]string, len(got))
			for i, rec := range got {
				data, err := json.Marshal(rec)
				if err != nil {
					t.Fatal(err)
				}
				gotJSON[i] = string(data)
			}
			if !reflect.DeepEqual(gotJSON, tt.want) {
				t.Fatalf("got %v want %v", gotJSON, tt.want)
			}
		})
	}
}
