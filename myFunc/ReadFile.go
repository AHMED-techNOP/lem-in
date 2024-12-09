package Tools

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	x "lem-in/structs"
)

func ReadFile(s string) error {
	var cordinate []string
	var lines []string
	text, err := os.ReadFile(s)
	if err != nil {
		return err
	}

	line := strings.Split(string(text), "\n")

	for i := 0; i < len(line); i++ {
		line := strings.TrimSpace(line[i])
		lines = append(lines, line)
	}

	n, err := strconv.Atoi(lines[0])
	if err != nil {
		return fmt.Errorf("%s", "ERROR: invalid number of Ants")
	}

	if n <= 0 {
		return fmt.Errorf("%s", "ERROR: invalid number of Ants")
	}

	x.Ants.Count = n
	c := 0
	for i := 0; i <= len(lines)-1; i++ {
		y := strings.Split(lines[i], " ")

		if lines[i] == "" || (len(lines[i]) != 0 && string(lines[i][0]) == "#" && string(lines[i][1]) != "#") {
			continue
		}

		if i > 0 && i < len(lines)-1 && len(strings.Split(lines[i], " ")) < len(strings.Split(lines[i+1], " ")) && string(lines[i+1][0]) != "#" && y[0] != "##start" && y[0] != "##end" {
			return fmt.Errorf("%s", "ERROR: invalid data format")
		}

		if i > 0 && len(strings.Split(lines[i], " ")) == 1 && !strings.Contains(lines[i], "-") && y[0] != "##start" && y[0] != "##end" {
			return fmt.Errorf("%s", "ERROR: invalid data format")
		}

		if i < len(lines)-1 && (y[0] == "##start" || y[0] == "##end") && len(strings.Split(lines[i+1], " ")) != 3 {
			return fmt.Errorf("%s", "ERROR: invalid data format")
		}

		if i != len(lines)-1 && lines[i] == "##start" {
			x.Ants.Start = strings.Fields(lines[i+1])[0]
		}

		if i != len(lines)-1 && lines[i] == "##end" {
			x.Ants.End = strings.Fields(lines[i+1])[0]
		}
		if lines[i] == "##start" || lines[i] == "##end" {
			c++
		}

		if strings.Contains(lines[i], "-") {
			x.Ants.Links = append(x.Ants.Links, strings.Split(lines[i], "-"))
		} else if strings.Contains(lines[i], " ") {
			k := strings.Split(lines[i], " ")
			y := strings.Join(k[1:], "")
			cordinate = append(cordinate, y)
			x.Ants.Rooms = append(x.Ants.Rooms, k[0])

		}

		if len(strings.Split(lines[i], " ")) != 1 && len(strings.Split(lines[i], " ")) != 3 {
			return fmt.Errorf("%s", "ERROR: invalid data format")
		}

	}

	for i := 0; i <= len(cordinate)-1; i++ {
		for j := 0; j <= len(cordinate)-1; j++ {
			if i != j && cordinate[i] == cordinate[j] {
				return fmt.Errorf("%s", "ERROR: invalid data format, rooms have the same cordinate")
			}
		}
	}

	if c != 2 {
		return fmt.Errorf("%s", "ERROR: invalid data format, ##start or ##end repeted")
	}
	links := ""
	f := strings.Join(x.Ants.Rooms, "")
	for _, t := range x.Ants.Links {
		L := strings.Join(t, "")
		links += L
	}

	for i, link := range x.Ants.Links {
		roomchecker := map[string]bool{}
		for _, room := range link {
			roomchecker[room] = true
		}
		for j, link := range x.Ants.Links {
			c := 0
			for _, room := range link {
				if i != j && roomchecker[room] {
					c++
				}
			}
			if c == 2 {
				return fmt.Errorf("%s", "ERROR: invalid data format, link repeted !!!")
			}

		}
	}

	for _, cor := range cordinate {
		_, err := strconv.Atoi(cor)
		if err != nil {
			return fmt.Errorf("%s", "ERROR: invalid data format, bad cordinate !!!")
		}
	}

	for _, x := range x.Ants.Links {
		for _, y := range x {
			if !strings.Contains(f, y) {
				return fmt.Errorf("%s", "ERROR: invalid data format, room in the links dosn't exist !")
			}
		}
	}
	for j, y := range x.Ants.Rooms {
		if !strings.Contains(links, y) {
			return fmt.Errorf("%s", "ERROR: invalid data format, room dosn't have a links !")
		}
		for i := 0; i < len(x.Ants.Rooms); i++ {
			if i != j && y == x.Ants.Rooms[i] {
				return fmt.Errorf("%s", "ERROR: invalid data format, room repeted !")
			}
		}
	}
	fmt.Println(string(text) + "\n")
	return nil
}
