func groupAnagrams(strs []string) [][]string {
  resMap := make(map[[26]int][]string)

  for i := 0; i<len(strs); i++{
	var key [26]int

	for j := 0; j<len(strs[i]);j++{
		key[strs[i][j]-'a']++
	}

	resMap[key] = append(resMap[key], strs[i])
  }

  res := make([][]string, 0, len(resMap))

  for _, strs := range resMap{
	res = append(res, strs)
  }

  return res
}
