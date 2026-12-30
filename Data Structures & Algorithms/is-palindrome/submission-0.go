func isAlphaNumeric(b byte) bool {
	if 'a' <= b && b <= 'z' {
		return true
	} else if 'A' <= b && b <= 'Z' {
		return true
	} else if '0' <= b && b <= '9' {
		return true
	} else {
		return false
	}
}

func isPalindrome(s string) bool {
	//Two pointers to the string, one from the start one from the end
	ptrLeft := 0
	ptrRight := len(s) - 1

	for ptrLeft < ptrRight {
		if !isAlphaNumeric(s[ptrLeft]) {
			ptrLeft++
			continue
		}
		if !isAlphaNumeric(s[ptrRight]) {
			ptrRight--
			continue
		}
		if unicode.ToLower(rune(s[ptrLeft])) != unicode.ToLower(rune(s[ptrRight])) {
			return false
		} else {
			ptrLeft++
			ptrRight--
		}
	}
	return true
}