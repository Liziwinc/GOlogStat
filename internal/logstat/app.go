package logstat

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
)


func ClassifyLine(line string) string {
	fields := strings.Fields(line) //TODO надо вынести в отдельную функцию

	if len(fields) < 3 {
		return "BROKEN"
	}

	if _, err := time.Parse(time.RFC3339, fields[0]); err != nil {
		return "BROKEN"
	}
	// return fields[1]
	level := fields[1]
	switch level {
	case "INFO", "ERROR", "WARN", "DEBUG":
		return level
	default:
		return "UNKNOWN"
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

func ScanFile(file *os.File) (map[string]int, map[string]int, int) {
	LevelTypeMap := make(map[string]int)
	ErrorsMsgMap := make(map[string]int)
	broken := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		can := ClassifyLine(line)
		if can != "BROKEN" {
			parts := strings.SplitN(line, " ", 3)
			LevelTypeMap[can]++
			if parts[1] == "ERROR" {
				ErrorsMsgMap[parts[2]]++
			}
		} else {
			broken++
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return LevelTypeMap, ErrorsMsgMap, broken
}

func PrintSortedMap(sortedSliceOfKeys []string, mapToPrint map[string]int) {
	for _, i := range sortedSliceOfKeys {
		fmt.Println(i, mapToPrint[i])
	}
}
