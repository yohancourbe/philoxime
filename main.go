package main

import (
	"fmt"
	"log"
	"os"
	"bufio"
	"path/filepath"
	"regexp"
	"slices"
)

func main() {
	directory := "."
	entries, err := os.ReadDir(directory)
	if err != nil {
		log.Fatalf("reading directory: %v", err)
	}

	var ululeFile, tipeeFile, patreonFile string

	reUlule := regexp.MustCompile(`(?i)ulule`)
	reTipee := regexp.MustCompile(`(?i)tipee`)
	rePatreon := regexp.MustCompile(`(?i)patreon`)

	for _, e := range entries {
		if e.IsDir() {
			continue
		}

		name := e.Name()
		fmt.Println("Checking file:", name)

		if rePatreon.MatchString(name) {
			patreonFile = filepath.Join(directory, name)
			continue
		}
		if reTipee.MatchString(name) {
			tipeeFile = filepath.Join(directory, name)
			continue
		}
		if reUlule.MatchString(name) {
			ululeFile = filepath.Join(directory, name)
			continue
		}
		_ = filepath.Ext(name)
	}

	if ululeFile == "" || tipeeFile == "" || patreonFile == "" {
		log.Fatalf("missing required files: ulule=%v tipee=%v patreon=%v", ululeFile, tipeeFile, patreonFile)
	}

	fmt.Println("")
	fmt.Println("---------------------------------------------------------------------------------------------------------------")
	fmt.Println("Found files:")
	fmt.Println(" - Ulule:", ululeFile)
	fmt.Println(" - Tipee:", tipeeFile)
	fmt.Println(" - Patreon:", patreonFile)
	fmt.Println("---------------------------------------------------------------------------------------------------------------")
	fmt.Println("")

	activeUlule, err := processUlule(ululeFile)
	if err != nil {
		log.Fatalf("processing ulule: %v", err)
	}
	fmt.Println("")
	fmt.Println("----------------------------------------------------------------------------------------------------------------")
	fmt.Println("")

	activeTipee, err := processTipee(tipeeFile)
	if err != nil {
		log.Fatalf("processing tipee: %v", err)
	}
	fmt.Println("")
	fmt.Println("----------------------------------------------------------------------------------------------------------------")
	fmt.Println("")

	activePatreon, err := processPatreon(patreonFile)
	if err != nil {
		log.Fatalf("processing patreon: %v", err)
	}
	fmt.Println("")
	fmt.Println("----------------------------------------------------------------------------------------------------------------")
	fmt.Println("")

	activeSet := make([]string, 0, len(activeUlule)+len(activeTipee)+len(activePatreon))

	activeSet = append(activeSet, activeUlule...)
	activeSet = append(activeSet, activeTipee...)
	activeSet = append(activeSet, activePatreon...)

	slices.Sort(activeSet)
	activeSet = slices.Compact(activeSet)

	fmt.Println("Processing invoked successfully")

	fmt.Println("")
	fmt.Printf("Total active supporters: %d\n", len(activeSet))
	fmt.Println("")

	fmt.Println("")
	fmt.Println("----------------------------------------------------------------------------------------------------------------")
	fmt.Println("Active supporters: ")
	fmt.Println("")
	for _, name := range activeSet {
		fmt.Print(name, ", ")
	}
	fmt.Println("")
	fmt.Println("----------------------------------------------------------------------------------------------------------------")
	fmt.Println("")

	fmt.Println("Made with ❤️  By Yohan Courbe for Philoxime")

	fmt.Print("Press 'Enter' to exit...")
	bufio.NewReader(os.Stdin).ReadBytes('\n') 
}
