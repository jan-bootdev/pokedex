package main

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{
			input: "  hello world  ",
			want:  []string{"hello", "world"},
		},
	}
	for _, c := range cases {
		got := cleanInput(c.input)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("cleanInput(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}
