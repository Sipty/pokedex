package main

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{input: "hello World", expected: []string{"hello", "world"}},
		{input: "Chramander Bulgeosaur", expected: []string{"chramander", "bulgeosaur"}},
		{input: "1 2 3 4 5 6 7 8 9 10", expected: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}},
	}
	for _, test := range tests {
		result := cleanInput(test.input)
		if !reflect.DeepEqual(result, test.expected) {
			t.Errorf("Expected %v, got %v", test.expected, result)
		}
	}
}