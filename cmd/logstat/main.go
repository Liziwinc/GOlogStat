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
		panic(err)
	}
	defer file.Close()

	res,err := logstat.ScanFile(file)

	fmt.Println("=====LEVEL/COUNT=====")
	logstat.PrintSortedMap(logstat.MapToSortSlice(res.LevelType), res.LevelType)

	fmt.Println("=====TOP 3 ERRORS=====")
	msgArrayOfErrors := logstat.MapToSortSlice(res.MessageError)
	logstat.PrintSortedMap(msgArrayOfErrors[:min(3, len(msgArrayOfErrors))], res.MessageError)

	fmt.Println("=====BROKEN=====")
	fmt.Println("BROKEN ", res.BrokenCount)
}
