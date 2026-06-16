// Command philoxime reads the supporter exports in the working directory,
// matching each configured provider to a file, and prints the merged set of
// active supporters across all providers.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/yohancourbe/philoxime/internal/supporters"
)

const divider = "----------------------------------------------------------------------------------------------------------------"

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

// run parses args, builds the active-supporter set and prints the report. It is
// the testable core of the command; main only wires it to os.Args and exit.
func run(args []string) error {
	fs := flag.NewFlagSet("philoxime", flag.ExitOnError)
	configPath := fs.String("config", "config.json", "path to the provider config file")
	dir := fs.String("dir", ".", "directory to scan for supporter exports")
	out := fs.String("out", "output.txt", "file to write the active-supporter list to")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := supporters.LoadConfig(*configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	files, err := supporters.MatchFiles(cfg, *dir)
	if err != nil {
		return fmt.Errorf("matching files: %w", err)
	}

	fmt.Printf("\n%s\nFound files:\n", divider)
	for _, p := range cfg.Providers {
		fmt.Printf(" - %s: %s\n", p.Name, files[p.Name])
	}
	fmt.Printf("%s\n\n", divider)

	var activeSet []string
	for _, p := range cfg.Providers {
		active, err := supporters.ProcessProvider(p, cfg.Output.Pattern, files[p.Name])
		if err != nil {
			return fmt.Errorf("processing %s: %w", p.Name, err)
		}
		activeSet = append(activeSet, active...)
		fmt.Printf("\n%s\n\n", divider)
	}

	slices.Sort(activeSet)
	activeSet = slices.Compact(activeSet)

	fmt.Println("Processing invoked successfully")
	fmt.Printf("\nTotal active supporters: %d\n\n", len(activeSet))

	list := strings.Join(activeSet, cfg.Output.Separator)

	fmt.Printf("\n%s\nActive supporters: \n\n", divider)
	fmt.Print(list)
	fmt.Printf("\n%s\n\n", divider)

	if err := os.WriteFile(*out, []byte(list+"\n"), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", *out, err)
	}
	fmt.Printf("Wrote %d active supporters to %s\n", len(activeSet), *out)

	fmt.Println("Made with ❤️  By Yohan Courbe for Philoxime")

	fmt.Print("Press 'Enter' to exit...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
	return nil
}
