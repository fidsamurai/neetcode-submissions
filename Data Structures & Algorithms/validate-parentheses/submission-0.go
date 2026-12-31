func isValid(s string) bool {
  //Pre-populate map with expected characters
  pairs := map[byte]byte {
	')': '(',
	']': '[',
	'}': '{',
  }
  //create stack slice which will loop though the string and populate stack if conditions are met.
  stack := []byte{}
  //Loop through bytes
  for i := 0; i < len(s); i++ {
	ch := s[i]
	if expectedOpen, isCloser := pairs[ch]; isCloser {
		if len(stack) == 0 || stack[len(stack)-1] != expectedOpen {
			return false
		}
		stack = stack[:len(stack)-1]
	} else {
		stack = append(stack, ch)
	}
  }
  return len(stack) == 0   
}