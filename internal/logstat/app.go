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
//TODO add ErrorsChek
func PrepareLine(line string) (string, []string) { 
	fields := strings.Fields(line)

	if len(fields) < 3 && len(fields) > 1 {
		return "BROKEN", fields
	} else if len(fields) < 1 {
		return "NULL", fields
	}

	if _, err := time.Parse(time.RFC3339, fields[0]); err != nil {
		return "BROKEN", fields
	}
	newLine := fields[1:2]
	newLine = append(newLine, strings.Join(fields[2:], " "))

	level := fields[1]
	switch level {
	case "INFO", "ERROR", "WARN", "DEBUG":
		return level, newLine
	default:
		return "UNKNOWN", newLine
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
		can, parts := PrepareLine(line)
		if can != "BROKEN" {
			LevelTypeMap[can]++
			if parts[0] == "ERROR" {
				ErrorsMsgMap[parts[1]]++
			}
		} else {
			broken++
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)//TODO fix Errors
	}
	return LevelTypeMap, ErrorsMsgMap, broken
}

func PrintSortedMap(sortedSliceOfKeys []string, mapToPrint map[string]int) {
	for _, i := range sortedSliceOfKeys {
		fmt.Println(i, mapToPrint[i])
	}
}
