package ledger

import (
	"fmt"
	"path/filepath"
	"testing"
)

func BenchmarkHistory100(b *testing.B) {
	l, err := Open(filepath.Join(b.TempDir(), "state"), 2)
	if err != nil {
		b.Fatal(err)
	}
	defer l.Close()
	for i := 0; i < 100; i++ {
		if _, _, err = l.Do("doctor-a", read(fmt.Sprintf("bench-%04d", i))); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		rows, err := l.History("patient-a")
		if err != nil || len(rows) != 100 {
			b.Fatal(err, len(rows))
		}
	}
}
