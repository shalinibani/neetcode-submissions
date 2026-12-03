func countComponents(n int, edges [][]int) int {
    graph := make([][]int, n)

	for _, e := range edges{
		graph[e[0]] = append(graph[e[0]], e[1])
		graph[e[1]] = append(graph[e[1]], e[0])
	}

  var dfs func(i int) 
  visit := make([]int, n) 
  dfs = func(i int) {
	visit[i] = 1

	for _, n := range graph[i]{
		if visit[n] == 1{
			continue
		}

		if visit[n] == 0{
			dfs(n)
		}
	}

	visit[i] = 2
  }

  components := 0

  for i := 0; i<n; i++{
	if visit[i] == 0{
		dfs(i)
		components++
	}
  }

  return components
}
