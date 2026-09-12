package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("vstore", flag.ContinueOnError)
	fs.SetOutput(errOut)
	file := fs.String("file", "vectors.jsonl", "vector store file")
	limit := fs.Int("limit", 5, "maximum query results")
	fs.Usage = func() {
		fmt.Fprintln(errOut, "usage: vstore [--file path] [--limit n] <put|query|list|delete> ...")
		fmt.Fprintln(errOut, "  put <id> <vec.json>")
		fmt.Fprintln(errOut, "  query <vec.json>")
		fmt.Fprintln(errOut, "  list")
		fmt.Fprintln(errOut, "  delete <id>")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rest := fs.Args()
	if len(rest) == 0 {
		fs.Usage()
		return 2
	}
	store := NewStore(*file)
	switch rest[0] {
	case "put":
		if len(rest) != 3 {
			fmt.Fprintln(errOut, "put needs an id and a vector file")
			return 2
		}
		values, err := readVectorFile(rest[2])
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		if err := store.Put(Vector{ID: rest[1], Values: values}); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		fmt.Fprintf(out, "stored %s (%d values)\n", rest[1], len(values))
	case "query":
		if len(rest) != 2 {
			fmt.Fprintln(errOut, "query needs a vector file")
			return 2
		}
		values, err := readVectorFile(rest[1])
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		matches, err := store.Query(values, *limit)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		for _, m := range matches {
			fmt.Fprintf(out, "%s %.4f\n", m.ID, m.Score)
		}
	case "list":
		if len(rest) != 1 {
			fmt.Fprintln(errOut, "list takes no arguments")
			return 2
		}
		vectors, err := store.List()
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		for _, v := range vectors {
			fmt.Fprintf(out, "%s %d %v\n", v.ID, len(v.Values), v.Values)
		}
	case "delete":
		if len(rest) != 2 {
			fmt.Fprintln(errOut, "delete needs an id")
			return 2
		}
		removed, err := store.Delete(rest[1])
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		if !removed {
			fmt.Fprintf(out, "not found: %s\n", rest[1])
			return 1
		}
		fmt.Fprintf(out, "deleted %s\n", rest[1])
	default:
		fs.Usage()
		return 2
	}
	return 0
}

func readVectorFile(path string) ([]float64, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var values []float64
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if len(values) == 0 {
		return nil, errors.New("vector file must contain a non-empty JSON array")
	}
	for _, x := range values {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, errors.New("vector file contains a non-finite value")
		}
	}
	return values, nil
}
