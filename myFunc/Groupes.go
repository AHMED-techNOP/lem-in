package Tools
import (
	x "lem-in/structs"
)
func FilterPath(Paths [][]string) {
	Groupe := [][]string{}
	for i := 0; i <= len(Paths)-1; i++ {
		check := make(map[string]bool)
		for j := 0; j <= len(Paths[i])-2; j++ {
			check[Paths[i][j]] = true
		}
		Groupe = append(Groupe, Paths[i])
		for l := 0; l <= len(Paths)-1; l++ {
			if i == l {
				continue
			}
			if allfalse(Paths[l], check) {
				for k := 0; k <= len(Paths[l])-2; k++ {
					check[Paths[l][k]] = true
				}
				Groupe = append(Groupe, Paths[l])
			}
		}
		x.Groupes = append(x.Groupes, Groupe)
		Groupe = [][]string{}
	}
	
}
func allfalse(s []string, check map[string]bool) bool {
	for i := 0; i <= len(s)-2; i++ {
		if check[s[i]] {
			return false
		}
	}
	return true
}