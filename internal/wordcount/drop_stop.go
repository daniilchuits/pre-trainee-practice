package wordcount

func DropStop(words []string) []string {

	if words == nil {
		return nil
	}

	res := make([]string, 0, len(words))

	for i := range words {

		if ok := isStopWord(words[i]); !ok {
			res = append(res, words[i])
		}
	}
	return res
}
