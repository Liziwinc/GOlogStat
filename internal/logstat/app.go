package logstat

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"
)

type Kind uint8

const (
	spaceLine Kind = iota
	correctLine
	brokenLine
	invalidLevel
)

type LineResult struct {
	Kind    Kind
	Level   string
	Message string
}

func PrepareLine(line string) LineResult {
	fields := strings.Fields(line)

	if len(fields) == 0 {
		return LineResult{Kind: spaceLine}
	}

	if len(fields) < 3 {
		return LineResult{Kind: brokenLine}
	}

	if _, err := time.Parse(time.RFC3339, fields[0]); err != nil {
		return LineResult{Kind: brokenLine}
	}

	switch fields[1] {
	case "INFO", "ERROR", "WARN", "DEBUG":
		return LineResult{
			Kind:    correctLine,
			Level:   fields[1],
			Message: strings.Join(fields[2:], " "),
		}
	default:
		return LineResult{Kind: invalidLevel}
	}
}

func MapToSortSlice(m map[string]int) []string {
	arr := slices.Collect(maps.Keys(m))
	slices.SortFunc(arr, func(a, b string) int {
		if m[a] != m[b] {
			return cmp.Compare(m[b], m[a])
		}
		return cmp.Compare(a, b)
	})
	return arr
}

type Result struct {
	LevelType    map[string]int
	MessageError map[string]int
	BrokenCount  int
}

func ScanFile(file io.Reader) (Result, error) {
	levelTypeMap := make(map[string]int)
	errorsMsgMap := make(map[string]int)
	broken := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		res := PrepareLine(line)
		if res.Kind == correctLine {
			levelTypeMap[res.Level]++
			if res.Level == "ERROR" {
				errorsMsgMap[res.Message]++
			}
		} else {
			broken++
		}
	}

	if err := scanner.Err(); err != nil {
		return Result{}, fmt.Errorf("scan log: %w", err)
	}

	return Result{
		LevelType:    levelTypeMap,
		MessageError: errorsMsgMap,
		BrokenCount:  broken,
	}, nil
}

func PrintSortedMap(sortedSliceOfKeys []string, mapToPrint map[string]int) {
	for _, i := range sortedSliceOfKeys {
		fmt.Println(i, mapToPrint[i])
	}
}
