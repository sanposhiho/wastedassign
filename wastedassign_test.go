package wastedassign_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sanposhiho/wastedassign/v2"
	"golang.org/x/tools/go/analysis/analysistest"
)

// TestAnalyzer is a test for Analyzer.
func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, wastedassign.Analyzer, "a")
}

// BenchmarkLargeTableDrivenTest guards against performance regressions on huge table-driven tests.
func BenchmarkLargeTableDrivenTest(b *testing.B) {
	for _, n := range []int{250, 1000} {
		b.Run(fmt.Sprintf("cases=%d", n), func(b *testing.B) {
			dir := b.TempDir()
			pkgDir := filepath.Join(dir, "src", "big")

			if err := os.MkdirAll(pkgDir, 0o755); err != nil {
				b.Fatal(err)
			}

			if err := os.WriteFile(filepath.Join(pkgDir, "big.go"), []byte(largeTableSource(n)), 0o600); err != nil {
				b.Fatal(err)
			}

			b.ResetTimer()

			for b.Loop() {
				analysistest.Run(b, dir, wastedassign.Analyzer, "big")
			}
		})
	}
}

func largeTableSource(n int) string {
	var sb strings.Builder

	sb.WriteString("package big\n\nimport \"testing\"\n\nfunc TestTable(t *testing.T) {\n")
	sb.WriteString("\ttests := []struct {\n\t\tname string\n\t\tin   int\n\t\twant int\n\t\ttags []string\n\t}{\n")

	for i := range n {
		fmt.Fprintf(&sb, "\t\t{name: \"case%d\", in: %d, want: %d, tags: []string{\"a\", \"b\"}},\n", i, i, i*2)
	}

	sb.WriteString("\t}\n\n\tfor _, tc := range tests {\n\t\tt.Run(tc.name, func(t *testing.T) {\n")
	sb.WriteString("\t\t\tif got := tc.in * 2; got != tc.want {\n\t\t\t\tt.Errorf(\"got %d\", got)\n\t\t\t}\n\t\t})\n\t}\n}\n")

	return sb.String()
}
