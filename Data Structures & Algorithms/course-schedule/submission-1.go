func canFinish(numCourses int, prerequisites [][]int) bool {
    graph := make([][]int, numCourses)

	for _, e := range prerequisites{
		u,v := e[0], e[1]
		graph[v] = append(graph[v], u)
	}

	visit := make([]int, numCourses)

	var dfs func(node int)bool

	 dfs = func(node int)bool{
		visit[node] = 1

		for _, n := range graph[node]{
			if visit[n] == 1{
				return false
			}

			if visit[n] == 0{
				if !dfs(n){
					return false
				}
			}

			if visit[n] == 2{
				continue
			}
		}

		visit[node] = 2
		return true
	}


	for i := 0; i<numCourses; i++{
		if visit[i] == 0{
			if !dfs(i){
				return false
			}
		}
	}

	return true
}
