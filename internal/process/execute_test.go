package process

import "testing"

func TestExecute(t *testing.T) {
	tt := []struct {
		block Block
		want  string
	}{
		{
			block: Block{
				Command: "cat",
				Input:   "Hello, world!",
			},
			want: "Hello, world!",
		},
		{
			block: Block{
				Command: "sed -e s/Find/Replace/g",
				Input:   "Find",
			},
			want: "Replace",
		},
	}

	for _, tc := range tt {
		t.Run(tc.want, func(t *testing.T) {
			if testing.Short() {
				t.SkipNow()
			}
			if err := tc.block.Execute(); err != nil {
				t.Fatalf("Execute() returned error: %v", err)
			}
			got := tc.block.Output
			if tc.want != got {
				t.Fatalf("Invalid execution, want %s, got %s", tc.want, got)
			}
		})
	}
}
