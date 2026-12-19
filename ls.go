package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "."
	// flag for -a 
	show_all := false

	for _, arg := range os.Args[1:] {
		if !strings.HasPrefix(arg, "-") {
			path = arg 
			continue
		}

		//  -l, -la, -a
		for _, char := range arg[1:] {
			switch char {
			case 'a':
				// show all 
				show_all = true

			// improper program usage
			default:
				fmt.Fprintf(os.Stderr, "usage: %s [-s] [path]\n", os.Args[0])
				os.Exit(1)
			}
		}
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var names []string 
	// go filters . and .. out of dirs, so we manually include them
	if show_all {
		names = append(names, ".", "..")
	}

	for _, entry := range entries {
		if !show_all && strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		names = append(names, entry.Name())
	}

	for _, name := range names {
		fmt.Println(name)
	}
}

