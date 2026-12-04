package main 

//Naive approach
func maxProfit(prices []int) int {
    results := []int{}

    for i := 0; i < len(prices); i++ {
        for j := i + 1; j < len(prices); j++ {
            profit := prices[j] - prices[i]
            results = append(results, profit)
        }
    }

    maxProfit := 0                  
    for _, p := range results {
        if p > maxProfit {
            maxProfit = p
        }
    }

    return maxProfit
}

//Optimized approach
func maxProfitV2(prices []int) int {
    maxProfit := 0
    minPrice := prices[0]

    for i := 0; i < len(prices); i++ {
        if prices[i] - minPrice > maxProfit {
            maxProfit = prices[i] - minPrice
        }
        if prices[i] < minPrice {
            minPrice = prices[i] 
        }
    }

    return maxProfit
}

//1299
func swap(arr []int) []int {
    num := -1

    for i := len(arr) - 1; i >= 0; i-- {
        cur := arr[i]
        arr[i] = num
        if cur > num {
            num = cur
        }
    }

    return arr
}

func longestCommonPrefix(strs []string) string{
    ref := strs[0]
    shortest := len(ref)

    if len(strs) == 1 {
        return ref
    }

    for i := 1; i < len(strs); i++ {
        word := strs[i]
        counter := 0
        limit := min(len(ref), len(word))

        for j := 0; j < limit; j++ {
            if ref[j] != word[j] {
                break
            }

            counter++
        }

        if counter < shortest {
			shortest = counter
		}
    }

    return ref[:shortest]
}

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
    merged := &ListNode{}
    tail := merged

    for list1 != nil && list2 != nil {
        if list1.Val <= list2.Val {
            tail.Next = list1
            list1 = list1.Next
        }else{
            tail.Next = list2
            list2 = list2.Next
        }

        tail = tail.Next
    }

    if list1 != nil {
        tail.Next = list1
    } else {
        tail.Next = list2
    }

    return merged.Next
}

func removeDuplicates(nums []int) int {

    if len(nums) ==  0 {
        return 0
    }

    counter := 1
    slow := 0

    for i := 1; i < len(nums); i++ {
        fast := i

        if nums[slow] == nums[fast] {
            continue
        }else {
            slow++
            nums[slow] = nums[fast]
            counter++
        }
    }

    return counter   
}

func removeElement(nums []int, val int) int {
    if len(nums) == 0 {
        return 0
    }

    counter := 0
    slow := -1

    for i := 0; i < len(nums); i++ {
        fast := i

        if nums[fast] == val {
            continue
        }else{
            slow++
            nums[slow] = nums[fast]
            counter++
        }

    }

    return counter
}

func searchInsert(nums []int, target int) int {
    index := len(nums)

    for i := 0; i < len(nums); i++ {
        if nums[i] >= target {
            index = i
            return index
        }
    }

    return index
}

func plusOne(digits []int) []int {
    for i := len(digits) - 1; i >= 0; i-- {
        if digits[i] < 9 {
            digits[i]++
            return digits
        }
        digits[i] = 0
    }
    return append([]int{1}, digits...)
}