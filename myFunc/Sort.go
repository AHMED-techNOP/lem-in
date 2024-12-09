package Tools

func Sort(Paths [][]string) {
	for i := 0; i <= len(Paths)-1; i++ {
		for j := 0; j <= len(Paths)-1; j++ {
			if len(Paths[i]) < len(Paths[j]) {
				Paths[i], Paths[j] = Paths[j], Paths[i]
			}
		}
	}
}
