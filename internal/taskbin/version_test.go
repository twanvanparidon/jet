package taskbin

import "testing"

func TestParseVersion(t *testing.T) {
	tests := []struct {
		out  string
		want [3]int
		ok   bool
	}{
		{"Task version: v3.40.0 (h1:1gKx+2UDz06Jtm0MBiN+EqVN87wWEyspuEze4LRGusk=)\n", [3]int{3, 40, 0}, true},
		{"3.53.1\n", [3]int{3, 53, 1}, true},
		{"devel\n", [3]int{}, false},
	}
	for _, tt := range tests {
		got, ok := ParseVersion(tt.out)
		if got != tt.want || ok != tt.ok {
			t.Errorf("ParseVersion(%q) = %v, %v; want %v, %v", tt.out, got, ok, tt.want, tt.ok)
		}
	}
}

func TestLess(t *testing.T) {
	if !less([3]int{3, 47, 9}, WindowsMinimum) || less([3]int{3, 48, 0}, WindowsMinimum) || less([3]int{4, 0, 0}, WindowsMinimum) {
		t.Error("version comparison is wrong")
	}
}
