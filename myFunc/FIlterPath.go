package Tools

import (
	"fmt"

	x "lem-in/structs"
)

func FindGroupes(Paths [][]string) [][]string {
	visited := make(map[string]bool)

	for in := 0; in <= len(Paths)-1; in++ {

		for i := 0; i <= len(Paths[in])-2; i++ {
			visited[Paths[in][i]] = true
		}
		for j := 0; j <= len(Paths[in])-2; j++ {
			if in != 0 && visited[Paths[in][j]] {
				fmt.Println(Paths[j][0])
				addpath := BFS2(Paths[j][0], x.Ants.End, x.Ants.Start, visited)
				if len(addpath) == 0 {
					continue
				}

				Paths = append(Paths, addpath)
			}
		}
	}
	fmt.Println(Paths)
	return Paths
}

func BFS2(st, end, start string, visited map[string]bool) []string {
	q := [][]string{{st}}

	visited[start] = true
	visited[st] = true

	for len(q) > 0 {

		Path := q[0]
		q = q[1:]

		node := Path[len(Path)-1]

		if node == end {
			return Path
		}

		for _, ne := range x.Graph[node] {
			if !visited[ne] {
				if ne != end {
					visited[ne] = true
				}

				newPath := append([]string{}, Path...)
				newPath = append(newPath, ne)
				q = append(q, newPath)

			}
		}

	}

	return nil
}
