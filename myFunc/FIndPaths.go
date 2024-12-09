package Tools

import (
	x "lem-in/structs"
)

func FindPath(start, end string) [][]string {
	Paths := [][]string{}

	for _, st := range x.Graph[start] {
		Path := BFS(st, end, start)
		Paths = append(Paths, Path)
	}

	return Paths
}

func BFS(st, end, start string) []string {
	q := [][]string{{st}}

	visited := make(map[string]bool)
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
				visited[ne] = true

				newPath := append([]string{}, Path...)
				newPath = append(newPath, ne)
				q = append(q, newPath)
			}
		}

	}

	return nil
}
