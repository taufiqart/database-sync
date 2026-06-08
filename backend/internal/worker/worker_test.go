package worker

import (
	"errors"
	"testing"
)

func TestSyncErrorIsRetryable(t *testing.T) {
	tests := []struct {
		code  ErrorCode
		retry bool
	}{
		{CodeConnErr, true},
		{CodeAuthErr, true},
		{CodeTimeoutErr, true},
		{CodeQueryErr, false},
		{CodeTypeErr, false},
		{CodeDiskErr, false},
	}

	for _, tt := range tests {
		err := &SyncError{Code: tt.code, Message: "test", Err: nil}
		got := err.IsRetryable()
		if got != tt.retry {
			t.Errorf("IsRetryable(%q) = %v, want %v", tt.code, got, tt.retry)
		}
	}
}

func TestSyncErrorError(t *testing.T) {
	err := &SyncError{Code: CodeConnErr, Message: "connection refused", Err: errors.New("dial tcp: refused")}
	msg := err.Error()
	if msg == "" {
		t.Fatal("SyncError.Error() returned empty")
	}
}

func TestSyncErrorUnwrap(t *testing.T) {
	inner := errors.New("inner error")
	err := &SyncError{Code: CodeQueryErr, Message: "query failed", Err: inner}
	if !errors.Is(err, inner) {
		t.Fatal("SyncError should wrap inner error")
	}
}

func TestSyncErrorWithoutInner(t *testing.T) {
	err := &SyncError{Code: CodeDiskErr, Message: "no space left"}
	msg := err.Error()
	if msg == "" {
		t.Fatal("SyncError.Error() without inner returned empty")
	}
}

func TestClassifyInsertErrorTimeout(t *testing.T) {
	orig := errors.New("connection timeout after 30s")
	syncErr := classifyInsertError(orig)
	if syncErr.Code != CodeTimeoutErr {
		t.Fatalf("classifyInsertError timeout: got code %q, want %q", syncErr.Code, CodeTimeoutErr)
	}
}

func TestClassifyInsertErrorDeadline(t *testing.T) {
	orig := errors.New("context deadline exceeded")
	syncErr := classifyInsertError(orig)
	if syncErr.Code != CodeTimeoutErr {
		t.Fatalf("classifyInsertError deadline: got code %q, want %q", syncErr.Code, CodeTimeoutErr)
	}
}

func TestClassifyInsertErrorDisk(t *testing.T) {
	orig := errors.New("no space left on device")
	syncErr := classifyInsertError(orig)
	if syncErr.Code != CodeDiskErr {
		t.Fatalf("classifyInsertError disk: got code %q, want %q", syncErr.Code, CodeDiskErr)
	}
}

func TestClassifyInsertErrorStorage(t *testing.T) {
	orig := errors.New("storage full")
	syncErr := classifyInsertError(orig)
	if syncErr.Code != CodeDiskErr {
		t.Fatalf("classifyInsertError storage: got code %q, want %q", syncErr.Code, CodeDiskErr)
	}
}

func TestClassifyInsertErrorSyntax(t *testing.T) {
	orig := errors.New("syntax error at or near \"SELECT\"")
	syncErr := classifyInsertError(orig)
	if syncErr.Code != CodeTypeErr {
		t.Fatalf("classifyInsertError syntax: got code %q, want %q", syncErr.Code, CodeTypeErr)
	}
}

func TestClassifyInsertErrorColumn(t *testing.T) {
	orig := errors.New("column \"foo\" of relation \"bar\" does not exist")
	syncErr := classifyInsertError(orig)
	if syncErr.Code != CodeTypeErr {
		t.Fatalf("classifyInsertError column: got code %q, want %q", syncErr.Code, CodeTypeErr)
	}
}

func TestClassifyInsertErrorGeneric(t *testing.T) {
	orig := errors.New("unique constraint violation")
	syncErr := classifyInsertError(orig)
	if syncErr.Code != CodeQueryErr {
		t.Fatalf("classifyInsertError generic: got code %q, want %q", syncErr.Code, CodeQueryErr)
	}
}

func TestDriverName(t *testing.T) {
	tests := []struct {
		dbType string
		want   string
	}{
		{"mysql", "mysql"},
		{"postgresql", "pgx"},
		{"sqlite", "sqlite3"},
		{"mongodb", ""},
		{"oracle", ""},
	}
	for _, tt := range tests {
		got := driverName(tt.dbType)
		if got != tt.want {
			t.Errorf("driverName(%q) = %q, want %q", tt.dbType, got, tt.want)
		}
	}
}

func TestQuoteIdent(t *testing.T) {
	tests := []struct {
		dbType string
		name   string
		want   string
	}{
		{"postgresql", "my_table", `"my_table"`},
		{"mysql", "my_table", "`my_table`"},
		{"sqlite", "my_table", "`my_table`"},
		{"mongodb", "my_table", "my_table"},
	}
	for _, tt := range tests {
		got := quoteIdent(tt.dbType, tt.name)
		if got != tt.want {
			t.Errorf("quoteIdent(%q, %q) = %q, want %q", tt.dbType, tt.name, got, tt.want)
		}
	}
}

func TestPlaceholder(t *testing.T) {
	if got := placeholder("postgresql", 0); got != "$1" {
		t.Fatalf("placeholder postgresql: got %q, want $1", got)
	}
	if got := placeholder("mysql", 0); got != "?" {
		t.Fatalf("placeholder mysql: got %q, want ?", got)
	}
	if got := placeholder("sqlite", 5); got != "?" {
		t.Fatalf("placeholder sqlite: got %q, want ?", got)
	}
}
