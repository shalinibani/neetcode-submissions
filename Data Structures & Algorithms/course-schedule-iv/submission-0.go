func checkIfPrerequisite(numCourses int, prerequisites [][]int, queries [][]int) []bool {
	graph := make([][]int, numCourses)

	for _, p := range prerequisites{
		graph[p[0]] = append(graph[p[0]], p[1])
	}

	res := make([]bool, len(queries))

	var dfs func(source, target int, visited []bool)bool

	dfs = func(source, target int, visited []bool)bool{
		if source == target{
			return true
		}
		visited[source] = true

		for _, n := range graph[source]{
			if visited[n]{
				continue
			}

			if dfs(n, target, visited){
				return true
			}
		}

		return false
	}

	var visited []bool

	for i := 0; i<len(queries); i++{
		visited = make([]bool, numCourses)
		res[i] = dfs(queries[i][0], queries[i][1], visited)
	}

	return res
}
