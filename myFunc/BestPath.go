package Tools

import (
	"strconv"

	x "lem-in/structs"
)

func PathAnts(Path [][]string, AntCount int) [][]string {
	for i := 0; i <= len(Path)-1; i++ {
		x.AntsRoom.LenPath = len(Path[i]) 
		for j := 0; j <= len(Path[i])-1; j++ {
			x.AntsRoom.Rooms = append(x.AntsRoom.Rooms, Path[i][j])
		}
		x.Ant = append(x.Ant, x.AntsRoom)
		x.AntsRoom.Rooms = []string{}
	}

	PathWalk := [][]string{}

	for l := 1; l <= AntCount; l++ {

		cur := 0
		for index, path := range x.Ant {
			if x.Ant[cur].LenPath > path.LenPath {
				cur = index
			}
		}

		p := make([]string, x.Ant[cur].LenPath-len(x.Ant[cur].Rooms))
		for _, room := range x.Ant[cur].Rooms {
			path := "L" + strconv.Itoa(l) + "-" + room
			p = append(p, path)
		}

		PathWalk = append(PathWalk, p)

		x.Ant[cur].LenPath++
	}
	return PathWalk
}
