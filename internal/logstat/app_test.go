package logstat

import "testing"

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
