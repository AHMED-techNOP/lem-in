package main

import (
	"fmt"
	"os"
	"sort"

	Tools "lem-in/myFunc"
	x "lem-in/structs"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR: invalid number of argument !")
		return
	}

	err := Tools.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}

	Tools.LinksFinder(x.Ants.Links)
	paths := Tools.FindPath(x.Ants.Start, x.Ants.End)
	Tools.Sort(paths)
	// fmt.Println("\n\n", paths)
	// Tools.FilterPath(x.Paths)
	// Tools.PathData(x.Groupes[0], x.Ants.Count)
	// fmt.Println(paths)
	AllPaths := Tools.FindGroupes(paths)

	Tools.FilterPath(AllPaths)

	// for _, r := range x.Groupes {
	// 	fmt.Println(r)
	// }

	gg := ChoosePath(x.Ants.Count)

	pathAnt := Tools.PathAnts(score[gg[0]][0], x.Ants.Count)
	Tools.PrintAnts(pathAnt)
}

var (
	sl    []int
	score = make(map[int][][][]string)
)

func ChoosePath(count int) []int {
	// fmt.Println(count)
	scoree := 0

	for i := 0; i <= len(x.Groupes)-1; i++ {
		for j := 0; j <= len(x.Groupes[i])-1; j++ {
			for k := 1; k <= len(x.Groupes[i][j])-2; k++ {
				scoree++
			}
		}
		scoree = scoree + 7*(count-len(x.Groupes[i]))
		sl = append(sl, scoree)
		score[scoree] = append(score[scoree], x.Groupes[i])
		scoree = 0
	}
	// fmt.Println(score)

	sort.Ints(sl)

	return sl
}
