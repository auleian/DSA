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

func TestMergeTwoLists(t *testing.T) {
    tests := []struct {
        list1 []int
        list2 []int
        want  []int
    }{
        {[]int{1, 2, 3}, []int{2, 4, 6}, []int{1, 2, 2, 3, 4, 6}},
        {[]int{1, 2}, []int{1, 2}, []int{1, 1, 2, 2}},
        {[]int{5}, []int{5}, []int{5, 5}},
        {[]int{}, []int{}, []int{}},
        {[]int{1, 2, 3}, []int{}, []int{1, 2, 3}},
        {[]int{}, []int{1, 2, 3}, []int{1, 2, 3}},
    }

    for _, tc := range tests {
        list1 := build(tc.list1...)
        list2 := build(tc.list2...)

        merged := mergeTwoLists(list1, list2)
        got := toSlice(merged)

        if len(got) != len(tc.want) {
            t.Errorf("mergeTwoLists(%v, %v) = %v, want %v",
                tc.list1, tc.list2, got, tc.want)
            continue
        }

        for i := range tc.want {
            if got[i] != tc.want[i] {
                t.Errorf("mergeTwoLists(%v, %v) = %v, want %v",
                    tc.list1, tc.list2, got, tc.want)
                break
            }
        }
    }
}


func TestRemoveDuplicates(t *testing.T) {
    tests := []struct {
        input []int
        want  int
        wantNums []int
    }{
        {[]int{1, 1, 2}, 2, []int{1, 2}},
        {[]int{0, 0, 1, 1, 2, 2, 3}, 4, []int{0, 1, 2, 3}},
        {[]int{1, 2, 3, 4}, 4, []int{1, 2, 3, 4}},
        {[]int{5, 5, 5}, 1, []int{5}},
        {[]int{1}, 1, []int{1}},
        {[]int{}, 0, []int{}},
    }

    for _, tc := range tests {
        nums := append([]int{}, tc.input...)

        got := removeDuplicates(nums)

        if got != tc.want {
            t.Errorf("removeDuplicates(%v) = %d, want %d",
                tc.input, got, tc.want)
            continue
        }

        for i := 0; i < got; i++ {
            if nums[i] != tc.wantNums[i] {
                t.Errorf("removeDuplicates(%v) modified nums to %v, want %v",
                    tc.input, nums[:got], tc.wantNums)
                break
            }
        }
    }
}


func TestSearchInsert(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   int
	}{
		{[]int{1, 3, 5, 6}, 5, 2},  // Target exists
		{[]int{1, 3, 5, 6}, 2, 1},  // Insert between elements
		{[]int{1, 3, 5, 6}, 7, 4},  // Insert at the end
		{[]int{1, 3, 5, 6}, 0, 0},  // Insert at the beginning
		{[]int{1}, 1, 0},           // Single element, target exists
		{[]int{1}, 2, 1},           // Single element, insert at end
		{[]int{}, 5, 0},            // Empty array
		{[]int{1, 3, 5, 6}, 4, 2},  // Between 3 and 5
	}

	for _, tc := range tests {
		got := searchInsert(tc.nums, tc.target)

		if got != tc.want {
			t.Errorf(
				"searchInsert(%v, %d) = %d; want %d",
				tc.nums, tc.target, got, tc.want,
			)
		}
	}
}