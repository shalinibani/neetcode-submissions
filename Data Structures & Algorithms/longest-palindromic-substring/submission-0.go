func longestPalindrome(s string) string {
	resLen := 0
	resStartIdx := 0


	for i := 0; i<len(s); i++{
		left, right := i,i

		// for odd length palindorme
		for left >=0 && right <len(s) && s[left] == s [right]{
			length := right - left + 1

			if length > resLen{
				resLen = length
				resStartIdx = left
			}

			left--
			right++
		}

		left, right = i,i+1

		// for even length palindrome
		for left >=0 && right <len(s) && s[left] == s [right]{
			length := right - left + 1 

			if length > resLen{
				resLen = length
				resStartIdx = left
			}

			left--
			right++
		} 
	}

	return s[resStartIdx:resStartIdx+resLen]
}
