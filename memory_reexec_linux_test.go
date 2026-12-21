//go:build linux

package main

import "testing"

func TestShouldReexecMallocArena(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want bool
	}{
		{
			name: "unset triggers reexec",
			env:  map[string]string{},
			want: true,
		},
		{
			name: "user override skips reexec",
			env:  map[string]string{"MALLOC_ARENA_MAX": "4"},
			want: false,
		},
		{
			name: "guard skips reexec",
			env:  map[string]string{mallocArenaReexecGuard: "1"},
			want: false,
		},
		{
			name: "both set skips reexec",
			env:  map[string]string{"MALLOC_ARENA_MAX": "2", mallocArenaReexecGuard: "1"},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := shouldReexecMallocArena(func(k string) string { return tc.env[k] })
			if got != tc.want {
				t.Fatalf("shouldReexecMallocArena() = %v, want %v", got, tc.want)
			}
		})
	}
}
