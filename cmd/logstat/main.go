package main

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

func classifyLine(line string)string{
	fields := strings.Fields(line)

	if len(fields) < 3 {
		return "BROKEN"
	}

	if _, err := time.Parse(time.RFC3339, fields[0]); err != nil {
		return "BROKEN"
	}

	level := fields[1]
	switch level{
	case "INFO", "ERROR", "WARN", "DEBUG":
		return level
	default:
		return "UNKNOWN"
	}
}

func main() {
	file, err := os.Open("./log/logstatus.log")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	level := make(map[string]int)
	mapError := make(map[string]int)
	scanner := bufio.NewScanner(file)
	broken := 0
	for scanner.Scan() {
		line := scanner.Text()
		// fmt.Println(line)
		parts := strings.SplitN(line, " ", 3)
		parts[1] = classifyLine(line)
		fmt.Println(parts)
		if parts[1] != "BROKEN"{
			level[parts[1]]++
		} else {
			broken++
		}
		if parts[1] == "ERROR" {
			mapError[parts[2]]++
		}
	}
	
	if scanner.Err(); err != nil {
		panic(err)
	}

	sl := slices.Collect(maps.Keys(level))
	slices.SortFunc(sl, func(a, b string) int {
		if level[a] != level[b] {
			return cmp.Compare(level[b], level[a])
		}
		return cmp.Compare(a, b)
	})
	for _, i := range sl {
		fmt.Println(i, level[i])
	}

	slErrors := slices.Collect(maps.Keys(mapError))
	slices.SortFunc(slErrors, func(a, b string) int {
		if mapError[a] != mapError[b] {
			return cmp.Compare(mapError[b], mapError[a])
		}
		return cmp.Compare(a, b)
	})

	for _, i := range slErrors { //TODO: сделать сортировку и топ 3 выводить
		fmt.Println(i, mapError[i])
	}

	fmt.Println("BROKEN  ", broken)

}
