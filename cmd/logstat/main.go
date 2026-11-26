package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

func main() {
	file, err := os.Open("./log/logstatus.log")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	level := make(map[string]int)
	mapError := make(map[string]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
		parts := strings.SplitN(line, " ", 3)
		level[parts[1]]++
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
	for _, i := range slErrors {
		fmt.Println(i, mapError[i])
	}

}
