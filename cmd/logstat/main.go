package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"gotest/internal/logstat"
	"io/fs"
	"os"
)

func main() {
	path := flag.String("file", "./log/logstatus.log", "Path to file")
	flag.Parse()
	file, err := os.Open(*path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintln(os.Stderr, "file does not exist")
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}

	defer file.Close()

	res, err := logstat.ScanFile(file)
	if err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			fmt.Fprintln(os.Stderr, "file too long")
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}

	fmt.Println("=====LEVEL/COUNT=====")
	logstat.PrintSortedMap(logstat.MapToSortSlice(res.LevelType), res.LevelType)

	fmt.Println("=====TOP 3 ERRORS=====")
	msgArrayOfErrors := logstat.MapToSortSlice(res.MessageError)
	logstat.PrintSortedMap(msgArrayOfErrors[:min(3, len(msgArrayOfErrors))], res.MessageError)

	fmt.Println("=====BROKEN=====")
	fmt.Println("BROKEN ", res.BrokenCount)
}
