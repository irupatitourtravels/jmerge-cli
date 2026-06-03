package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type config struct {
	files     []string
	keyField  string
	timeField string
	outPath   string
	help      bool
}

const usage = `Usage: jmerge [files...] [options]

Merge JSONL files by key. The newest record per key wins.

Options:
  --key NAME         key field (default "id")
  --time-field NAME  timestamp field used to pick newest (default "updated_at")
  --out PATH         write merged JSONL to PATH instead of stdout
  -h, --help         show this help
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "jmerge:", err)
		return 2
	}
	if cfg.help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if len(cfg.files) == 0 {
		fmt.Fprintln(stderr, "jmerge: no input files")
		return 2
	}
	records, err := mergeFiles(cfg.files, mergeOptions{KeyField: cfg.keyField, TimeField: cfg.timeField})
	if err != nil {
		fmt.Fprintln(stderr, "jmerge:", err)
		return 1
	}
	if cfg.outPath == "" {
		err = writeRecords(stdout, records)
	} else {
		err = writeFile(cfg.outPath, records)
	}
	if err != nil {
		fmt.Fprintln(stderr, "jmerge:", err)
		return 1
	}
	return 0
}

func parseArgs(args []string) (config, error) {
	cfg := config{keyField: "id", timeField: "updated_at"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			cfg.help = true
		case arg == "--key" || arg == "--time-field" || arg == "--out":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("missing value for %s", arg)
			}
			i++
			if err := setOption(&cfg, strings.TrimPrefix(arg, "--"), args[i]); err != nil {
				return cfg, err
			}
		case strings.HasPrefix(arg, "--key="):
			cfg.keyField = strings.TrimPrefix(arg, "--key=")
		case strings.HasPrefix(arg, "--time-field="):
			cfg.timeField = strings.TrimPrefix(arg, "--time-field=")
		case strings.HasPrefix(arg, "--out="):
			cfg.outPath = strings.TrimPrefix(arg, "--out=")
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown option %s", arg)
		default:
			cfg.files = append(cfg.files, arg)
		}
	}
	if cfg.keyField == "" {
		return cfg, fmt.Errorf("key field cannot be empty")
	}
	if cfg.timeField == "" {
		return cfg, fmt.Errorf("time field cannot be empty")
	}
	return cfg, nil
}

func setOption(cfg *config, name, value string) error {
	switch name {
	case "key":
		cfg.keyField = value
	case "time-field":
		cfg.timeField = value
	case "out":
		cfg.outPath = value
	default:
		return fmt.Errorf("unknown option --%s", name)
	}
	return nil
}

func writeRecords(w io.Writer, records []Record) error {
	enc := json.NewEncoder(w)
	for _, rec := range records {
		if err := enc.Encode(rec); err != nil {
			return err
		}
	}
	return nil
}

func writeFile(path string, records []Record) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = writeRecords(f, records)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
