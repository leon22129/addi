package LLM

import "regexp"

func WordCount(value string) int {

	vv := len(value)
	if vv > 0 {
		vvv := int(vv / 5)

		kk := WordCountOld(value)
		if kk > vvv {
			return kk
		} else {
			return vvv
		}
	} else {
		return 0
	}
}

func WordCountOld(value string) int {
	// Match non-space character sequences.
	re := regexp.MustCompile(`[\S]+`)

	// Find all matches and return count.
	results := re.FindAllString(value, -1)
	return len(results)
}
