package Dependencies

import (
	"fmt"
	"strings"
	"testing"
)

// BenchmarkParseReaderLargeMap measures parsing a map near the backend's room limit.
func BenchmarkParseReaderLargeMap(b *testing.B) {
	var input strings.Builder
	input.WriteString("100\n##start\nstart 0 0\n##end\nend 999 0\n")
	for i := 1; i < 999; i++ {
		fmt.Fprintf(&input, "r%d %d 0\n", i, i)
	}
	input.WriteString("start-r1\n")
	for i := 1; i < 998; i++ {
		fmt.Fprintf(&input, "r%d-r%d\n", i, i+1)
	}
	input.WriteString("r998-end\n")
	data := input.String()
	b.ReportAllocs()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		graph, copied, err := ParseReader(strings.NewReader(data))
		if err != nil || len(graph.Rooms) != 1000 || copied != data {
			b.Fatalf("unexpected parse result: %v", err)
		}
	}
}
