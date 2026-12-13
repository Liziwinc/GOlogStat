package logstat

import (
	"bufio"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestPrepareLine(t *testing.T) {
	tests := []struct {
		name string
		line string
		want LineResult
	}{
		{
			name: "пустая строка",
			line: "",
			want: LineResult{Kind: spaceLine, Level: "", Message: ""},
		}, {
			name: "строка из пробелов",
			line: "         ",
			want: LineResult{Kind: spaceLine, Level: "", Message: ""},
		}, {
			name: "валидная INFO",
			line: "2026-11-23T10:15:00Z INFO user logged in",
			want: LineResult{Kind: correctLine, Level: "INFO", Message: "user logged in"},
		}, {
			name: "валидная ERROR с сообщением из трёх слов",
			line: "2026-11-23T10:15:03Z ERROR db connection refused",
			want: LineResult{Kind: correctLine, Level: "ERROR", Message: "db connection refused"},
		}, {
			name: "несколько пробелов между словами",
			line: "2026-11-23T10:15:03Z ERROR   db  connection    refused",
			want: LineResult{Kind: correctLine, Level: "ERROR", Message: "db connection refused"},
		}, {
			name: "TRACE",
			line: "2026-11-23T10:15:02Z TRACE retry attempt 2",
			want: LineResult{Kind: invalidLevel, Level: "", Message: ""},
		}, {
			name: "невалидная дата",
			line: "2026-11-23 ERROR retry attempt 2",
			want: LineResult{Kind: brokenLine, Level: "", Message: ""},
		}, {
			name: "два токена",
			line: "2026-11-23T10:15:03Z ERROR",
			want: LineResult{Kind: brokenLine, Level: "", Message: ""},
		}, {
			name: "три токена",
			line: "2026-11-23T10:15:03Z ERROR db",
			want: LineResult{Kind: correctLine, Level: "ERROR", Message: "db"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := PrepareLine(tc.line)
			if got != tc.want {
				t.Errorf("PrepareLine(%q) = %+v, want %+v", tc.line, got, tc.want)
			}
		})
	}
}

func TestScanFile(t *testing.T) {
	input := strings.Join([]string{
		"2026-11-23T10:15:00Z INFO user logged in",
		"2026-11-23T10:15:01Z ERROR db connection refused",
		"2026-11-23T10:15:02Z WARN disk usage high",
		"2026-11-23T10:15:03Z DEBUG cache hit",
		"broken line without timestamp",
		"2026-11-23T10:15:04Z ERROR",
		"2026-11-23T10:15:05Z TRACE unknown level",
	}, "\n")

	got, err := ScanFile(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ScanFile() unexpected error: %v", err)
	}

	wantLevelType := map[string]int{
		"INFO":  1,
		"ERROR": 1,
		"WARN":  1,
		"DEBUG": 1,
	}
	wantMessageError := map[string]int{
		"db connection refused": 1,
	}
	wantBrokenCount := 3

	if !maps.Equal(got.LevelType, wantLevelType) {
		t.Errorf("LevelType = %v, want %v", got.LevelType, wantLevelType)
	}
	if !maps.Equal(got.MessageError, wantMessageError) {
		t.Errorf("MessageError = %v, want %v", got.MessageError, wantMessageError)
	}
	if got.BrokenCount != wantBrokenCount {
		t.Errorf("BrokenCount = %d, want %d", got.BrokenCount, wantBrokenCount)
	}
}

func TestScanFileScannerError(t *testing.T) {
	longLine := strings.Repeat("a", 100*1024)

	got, err := ScanFile(strings.NewReader(longLine))
	if !errors.Is(err, bufio.ErrTooLong) {
		t.Fatalf("ScanFile() error = %v, want errors.Is(_, bufio.ErrTooLong)", err)
	}

	if got.LevelType != nil || got.MessageError != nil || got.BrokenCount != 0 {
		t.Errorf("ScanFile() result = %+v, want zero Result", got)
	}
}

func TestMapToSortSliceTieBreak(t *testing.T) {
	input := map[string]int{
		"zeta":  2,
		"alpha": 2,
		"beta":  5,
		"gamma": 1,
	}

	got := MapToSortSlice(input)
	want := []string{"beta", "alpha", "zeta", "gamma"}

	if !slices.Equal(got, want) {
		t.Errorf("MapToSortSlice(%v) = %v, want %v", input, got, want)
	}
}

func TestScanFileEmptyInput(t *testing.T) {
	got, err := ScanFile(strings.NewReader(""))
	if err != nil {
		t.Fatalf("ScanFile(\"\") unexpected error: %v", err)
	}

	if got.LevelType == nil || len(got.LevelType) != 0 {
		t.Errorf("LevelType = %#v, want non-nil empty map", got.LevelType)
	}
	if got.MessageError == nil || len(got.MessageError) != 0 {
		t.Errorf("MessageError = %#v, want non-nil empty map", got.MessageError)
	}
	if got.BrokenCount != 0 {
		t.Errorf("BrokenCount = %d, want 0", got.BrokenCount)
	}
}
