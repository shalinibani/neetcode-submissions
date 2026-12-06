func findRedundantConnection(edges [][]int) []int {
    n := len(edges) +1
	graph := make([][]int, n)

	for _, e := range edges{
		graph[e[0]] = append(graph[e[0]], e[1])
		graph[e[1]] = append(graph[e[1]], e[0])
	}

	var dfs func(current, target, parent int) bool
	var visited []bool

	dfs = func(current, target, parent int) bool{
		if current == target{
			return true
		}

		visited[current] = true

		for _, n := range graph[current]{
			if n == parent || visited[n]{
				continue
			}

			if dfs(n, target, current){
				return true
			}
		}

		return false
	}

	for i := len(edges)-1 ; i>=0; i--{
		// temporarily remove edge u,v

		u, v := edges[i][0], edges[i][1]

		for j, n := range graph[u]{
			if n == v{
				graph[u] = append(graph[u][:j], graph[u][j+1:]...)
				break
			}
		}

		for j, n := range graph[v]{
			if n == u{
				graph[v] = append(graph[v][:j], graph[v][j+1:]...)
				break
			}
		}

		visited = make([]bool, n)
		// dfs to check if a path still exists between u and v
		// if it does, return that edge otherwise, it means the graph
		// is now disconnected. So restore the edge.
		if dfs(u,v,-1){
			return edges[i]
		}

		graph[u] = append(graph[u], v)
		graph[v] = append(graph[v], u)
	}

	return nil
}
