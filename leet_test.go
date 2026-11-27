package main

import "testing"

func TestSwap(t *testing.T){
	tests := []struct{
		input []int
		want []int
	}{
		{[]int{3,9,2,5}, []int{9,9,5,-1}},
	}

	for _, tc := range tests {
		got := swap(tc.input)
		if len(got) != len(tc.want) {
			t.Fatalf("got %v, want %v", got, tc.want)
		}
		for i := range tc.want {
			if got[i] != tc.want[i] {
				t.Errorf("got %v, want %v", got, tc.want)
				break
			}
		}
	}

}

func TestLongestCommonPrefix(t *testing.T){
	tests := []struct{
		input []string
		want string
	}{
		{[]string{"flower","flow","flight"}, "fl"},
		{[]string{"abcd", "abed", "ebcd"}, ""},
		{[]string{"dog","racecar","car"}, ""},
		{[]string{"flow","flower"}, "flow"},
		{[]string{"abcd","xbcd"}, ""},
		{[]string{"abcd"}, "abcd"},
		{[]string{"flower", "flow"}, "flow"},
		{[]string{"", "abc"}, ""},
		{[]string{"abc", ""}, ""},
		{[]string{"ab", "ab"}, "ab"},
		{[]string{"abc", "axc"}, "a"},
		{[]string{"abc", "abd", "abc"}, "ab"},
	}

	for _, tc := range tests {
		got := longestCommonPrefix(tc.input)
		if got != tc.want {
			t.Errorf("longestCommonPrefix(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

