package Tools

import (
	x "lem-in/structs"
)

func LinksFinder(Links [][]string) {
	for _, sl := range Links {
		for _, str := range sl {
			_, ok := x.Graph[str]
			if ok {
				continue
			}
			for _, sl1 := range Links {
				for i, str2 := range sl1 {
					if str == str2 {
						if i == 0 {
							x.Graph[str] = append(x.Graph[str], sl1[i+1])
						} else {
							x.Graph[str] = append(x.Graph[str], sl1[i-1])
						}
					}
				}
			}
		}
	}
}
