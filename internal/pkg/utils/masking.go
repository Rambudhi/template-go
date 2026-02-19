package utils

// MaskBeginning apply masks to start of string, keeping the end
func MaskBeginning(strToMask string, keepLast int) string {
	if strToMask == "" {
		return strToMask
	}

	length := len(strToMask)
	if keepLast >= length {
		return strToMask // Don't mask very short strings
	}

	endIdx := length - keepLast
	numOfMasks := len(strToMask[:endIdx])
	result := ""

	for range numOfMasks {
		result += "*"
	}

	return result + strToMask[endIdx:]
}

// MaskEnd apply masks to end of string, keeping the start
func MaskEnd(strToMask string, keepStart int) string {
	if strToMask == "" {
		return strToMask
	}

	length := len(strToMask)
	if keepStart >= length {
		return strToMask // Don't mask very short strings
	}

	strStart := strToMask[:keepStart]
	result := ""

	for range len(strStart) {
		result += "*"
	}

	return strStart + result
}

// MaskAll just completely replaces the string with ****MASKED****
func MaskAll(strToMask string) string {
	return "****MASKED****"
}
