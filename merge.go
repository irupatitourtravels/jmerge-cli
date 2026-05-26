package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Record map[string]any

type mergeOptions struct {
	KeyField  string
	TimeField string
}

func mergeFiles(paths []string, opts mergeOptions) ([]Record, error) {
	files := make([]*os.File, 0, len(paths))
	readers := make([]io.Reader, 0, len(paths))
	defer func() {
		for _, f := range files {
			_ = f.Close()
		}
	}()
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", path, err)
		}
		files = append(files, f)
		readers = append(readers, f)
	}
	return mergeReaders(readers, opts)
}

func mergeReaders(readers []io.Reader, opts mergeOptions) ([]Record, error) {
	if opts.KeyField == "" {
		return nil, fmt.Errorf("key field is required")
	}
	if opts.TimeField == "" {
		opts.TimeField = "updated_at"
	}
	store := newRecordStore(opts)
	for i, reader := range readers {
		if err := readJSONL(reader, store.add); err != nil {
			return nil, fmt.Errorf("reader %d: %w", i+1, err)
		}
	}
	return store.sorted(), nil
}

type recordStore struct {
	opts    mergeOptions
	records map[string]Record
}

func newRecordStore(opts mergeOptions) *recordStore {
	return &recordStore{opts: opts, records: make(map[string]Record)}
}

func (s *recordStore) add(rec Record) error {
	key, err := recordKey(rec, s.opts.KeyField)
	if err != nil {
		return err
	}
	if current, ok := s.records[key]; ok && !isNewer(rec, current, s.opts.TimeField) {
		return nil
	}
	s.records[key] = rec
	return nil
}

func (s *recordStore) sorted() []Record {
	keys := make([]string, 0, len(s.records))
	for key := range s.records {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]Record, 0, len(keys))
	for _, key := range keys {
		out = append(out, s.records[key])
	}
	return out
}

func recordKey(rec Record, field string) (string, error) {
	value, ok := rec[field]
	if !ok || value == nil {
		return "", fmt.Errorf("record missing key field %q", field)
	}
	switch v := value.(type) {
	case string:
		if v == "" {
			return "", fmt.Errorf("record has empty key field %q", field)
		}
		return v, nil
	case json.Number:
		return v.String(), nil
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	default:
		return fmt.Sprint(v), nil
	}
}

func isNewer(candidate, current Record, field string) bool {
	candidateTime, candidateOK := timestampValue(candidate[field])
	currentTime, currentOK := timestampValue(current[field])
	if candidateOK && currentOK {
		return candidateTime >= currentTime
	}
	if candidateOK != currentOK {
		return candidateOK
	}
	return true
}

func timestampValue(value any) (float64, bool) {
	switch v := value.(type) {
	case json.Number:
		number, err := v.Float64()
		if err == nil {
			return number, true
		}
	case float64:
		return v, true
	case string:
		if parsed, err := time.Parse(time.RFC3339Nano, v); err == nil {
			return float64(parsed.UnixNano()), true
		}
		if number, err := strconv.ParseFloat(v, 64); err == nil {
			return number, true
		}
	}
	return 0, false
}

func readJSONL(reader io.Reader, handle func(Record) error) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.UseNumber()
		var rec Record
		if err := decoder.Decode(&rec); err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
		if rec == nil {
			return fmt.Errorf("line %d: expected JSON object", line)
		}
		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			if err == nil {
				return fmt.Errorf("line %d: multiple JSON values", line)
			}
			return fmt.Errorf("line %d: %w", line, err)
		}
		if err := handle(rec); err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}
