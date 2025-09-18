package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
	"sort"
	"strings"

	"github.com/schollz/progressbar/v3"
)

// Prints score breakdown if true
const DEBUG = false
const TEST = false

func main() {
	help := flag.Bool("help", false, "Show usage information")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] [prior-guesses] [prior-outcomes]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nOptions:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nArguments:\n")
		fmt.Fprintf(os.Stderr, "  prior-guesses    Comma-separated list of prior guess words (e.g., 'apple,stone')\n")
		fmt.Fprintf(os.Stderr, "  prior-outcomes   Comma-separated list of outcome strings, one per guess (e.g., 'GY_GY,g...y')\n")
		fmt.Fprintf(os.Stderr, "                   where G=match, Y=partial, anything_else=elimination\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s 'apple,stone' 'GY_GY,g...y'\n", os.Args[0])
	}
	flag.Parse()

	if *help {
		flag.Usage()
		os.Exit(0)
	}

	args := flag.Args()
	var priorGuesses string
	var priorOutcomes string

	if len(args) >= 2 {
		priorGuesses = args[0]
		priorOutcomes = args[1]
	} else if len(args) == 1 {
		panic("Both prior-guesses and prior-outcomes must be provided as positional arguments")
	}
	// If no args, priorGuesses and priorOutcomes remain empty strings

	// Start CPU profiling
	f, err := os.Create("cpu.prof")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	pprof.StartCPUProfile(f)
	defer pprof.StopCPUProfile()

	w := NewWordList("list.txt")
	base_possibilities := AllPossibilities(w)

	// Parse and apply prior guesses if provided
	if priorGuesses != "" || priorOutcomes != "" {
		if priorGuesses == "" || priorOutcomes == "" {
			panic("Both prior-guesses and prior-outcomes must be provided together")
		}
		guessList := strings.Split(priorGuesses, ",")
		outcomeList := strings.Split(priorOutcomes, ",")
		if len(guessList) != len(outcomeList) {
			panic("Number of prior guesses must match number of prior outcomes")
		}
		for idx, guessStr := range guessList {
			guess := NewWord(strings.TrimSpace(guessStr))
			outcome := strings.TrimSpace(outcomeList[idx])
			if len(outcome) != 5 {
				panic(fmt.Sprintf("Outcome for guess '%s' must be exactly 5 characters", guessStr))
			}
			for pos, char := range outcome {
				letter := guess[pos]
				switch char {
				case 'G', 'g':
					base_possibilities = base_possibilities.Intersect(&w.Matches[pos][letter])
				case 'Y', 'y':
					base_possibilities = base_possibilities.Intersect(&w.PartialMatches[pos][letter])
				default:
					base_possibilities = base_possibilities.Intersect(&w.Eliminations[letter])
				}
			}
		}
	}

	var guesses []Word
	file, err := os.Open("guesses.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var i = 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		guesses = append(guesses[:], *NewWord(line))
		i += 1
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	scores := make(map[Word]float64)
	bar := progressbar.Default(int64(len(guesses)))
	for _, word := range guesses {
		bar.Add(1)
		scores[word] = w.ScoreGuess(&word, 0, base_possibilities, "")
	}
	bar.Finish()
	fmt.Println()

	var filteredGuesses []Word
	for _, word := range guesses {
		if scores[word] > 0 {
			filteredGuesses = append(filteredGuesses, word)
		}
	}
	guesses = filteredGuesses

	sort.Slice(guesses, func(i, j int) bool {
		si := scores[guesses[i]]
		sj := scores[guesses[j]]
		if si != sj {
			return si > sj
		}
		// If scores are equal, prefer guesses that are in the WordList
		inListI := w.Has(&guesses[i])
		inListJ := w.Has(&guesses[j])
		if inListI && !inListJ {
			return true
		}
		if !inListI && inListJ {
			return false
		}
		// If both or neither in WordList, prefer those in remaining possibilities
		inPossI := base_possibilities.Contains(&guesses[i])
		inPossJ := base_possibilities.Contains(&guesses[j])
		if inPossI && !inPossJ {
			return true
		}
		if !inPossI && inPossJ {
			return false
		}
		// If tie, maintain original order
		return i < j
	})

	var uniqueGuesses []Word
	seenScores := make(map[float64]bool)
	for _, guess := range guesses {
		score := scores[guess]
		if !seenScores[score] {
			uniqueGuesses = append(uniqueGuesses, guess)
			seenScores[score] = true
		}
	}

	if len(uniqueGuesses) == 0 {
		fmt.Println(base_possibilities.String())
		return
	}
	fmt.Printf("Top guesses:")
	if base_possibilities.length < 50 {
		fmt.Printf("                 | Remaining possibilities:")
	}
	fmt.Printf("\n----------------------------- ")
	if base_possibilities.length < 20 {
		fmt.Printf("--------------------------")
	}
	fmt.Println()
	for i := range 20 {
		if i >= len(uniqueGuesses) && i*3 >= int(base_possibilities.length) {
			break
		}
		if i >= len(uniqueGuesses) {
			fmt.Printf("                            ")
		} else {
			fmt.Printf("Word: %s, Score: %f", uniqueGuesses[i].String(), scores[uniqueGuesses[i]])
		}
		if base_possibilities.length < 50 {
			fmt.Printf(" | ")
			for j := i*3; j < (i+1)*3 && j < int(base_possibilities.length); j++ {
				fmt.Printf("%s ", w.List[base_possibilities.list[j]].String())
			}
		}
		fmt.Println()
	}
	fmt.Printf("Worst guess: %s, Score: %f\n", uniqueGuesses[len(uniqueGuesses)-1].String(), scores[uniqueGuesses[len(uniqueGuesses)-1]])
	fmt.Println(base_possibilities.length, "possible words remain")
}
