package arrays

// 28.05.2026

// you are given integer array nums with length n
// create array ans where ans[i] = nums[i] and
// ans[i+n] = nums[i] for 0 <= i <= n

// two pass solution
// time complexity: O(n)
// space complexity: O(n)
func getConcatenation1(nums []int) []int {
	ans := make([]int, 0, 2*len(nums))

	for i := 0; i < 2; i++ {
		for j := 0; j < len(nums); j++ {
			ans = append(ans, nums[j])
		}
	}

	return ans
}

// one pass solution
// time complexity: O(n)
// space complexity: O(n)
func getConcatenation2(nums []int) []int {
	ans := make([]int, 2*len(nums))

	for i := 0; i < len(nums); i++ {
		ans[i] = nums[i]
		ans[i+len(nums)] = nums[i]
	}

	return ans
}

// modulo solution
// time complexity: O(n)
// space complexity: O(n)
func getConcatenation3(nums []int) []int {
	ans := make([]int, 0, 2*len(nums))
	n := len(nums)

	for i := 0; i < 2*n; i++ {
		ans = append(ans, nums[i%n])
	}

	return ans
}
