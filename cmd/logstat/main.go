package main

import (
	"flag"
	"fmt"
	"gotest/internal/logstat"
	"os"
)

func main() {
	pathfile := flag.String("file", "./log/logstatus.log", "Path to fail")
	flag.Parse()
	file, err := os.Open(*pathfile)
	if err != nil {
		panic(err) //TODO fix Errors
	}
	defer file.Close() //TODO fix Errors

	LevelTypeMap, ErrorsMsgMap, broken := logstat.ScanFile(file)

	fmt.Println("=====LEVEL/COUNT=====")
	logstat.PrintSortedMap(logstat.MapToSortSlice(LevelTypeMap), LevelTypeMap)

	fmt.Println("=====TOP 3 ERRORS=====")
	msgArrayOfErrors := logstat.MapToSortSlice(ErrorsMsgMap)
	logstat.PrintSortedMap(msgArrayOfErrors[:min(3, len(msgArrayOfErrors))], ErrorsMsgMap)

	fmt.Println("=====BROKEN=====")
	fmt.Println("BROKEN ", broken)
}
