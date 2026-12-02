func findOrder(numCourses int, prerequisites [][]int) []int {
    graph := make([][]int, numCourses)

	for _, c := range prerequisites{
		graph[c[1]] = append(graph[c[1]], c[0])
	}

	visit := make([]int, numCourses)

	var dfs func(i int)bool

	var res []int

	dfs = func(i int) bool{
		visit[i] = 1

		for _, n := range graph[i]{
			if visit[n] == 2{
				continue
			}

			if visit[n] == 1{
				return false
			}

			if !dfs(n){
				return false
			}

			
		}
		
		visit[i] = 2

		res = append(res, i)
		return true
	}

	for i := 0; i<numCourses; i++{
		if visit[i] == 0{
			if !dfs(i){
				return []int{}
			}
		}
	}

	for i,j:=0, len(res)-1; i<len(res)/2; i,j=i+1,j-1{
		res[i], res[j] = res[j], res[i]
	}

	return res
}
