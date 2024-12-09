package x

var Ants struct {
	Count     int
	Start     string
	End       string
	Rooms     []string
	Links     [][]string
}

var (
	Graph   = make(map[string][]string)
	Paths   [][]string
	Groupes = [][][]string{}
)

var AntsRoom struct {
	LenPath int
	Rooms   []string
}

var Ant []struct {
	LenPath int
	Rooms   []string
}