package main

import (
	"bufio"
	"os"
	"strings"
	"fmt"
)

const WORD_LIST_SIZE = 2315

type WordList struct {
	List [WORD_LIST_SIZE]Word
	// map a letter in a position to all the words with the same letter in the same position
	Matches [5][26]Possibilities // 5*26*2315*bool = 300,950 Bytes
	// map a letter in a position to all the words with the same letter in a different position
	PartialMatches [5][26]Possibilities
	// map a letter to all the words without that letter
	Eliminations [26]Possibilities
	intersections [5][3]*Possibilities // reused to avoid garbage collection overhead
}

func NewWordList(source string) (w *WordList) {
	w = &WordList{}

	file, err := os.Open(source)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var i = 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		w.List[i] = *NewWord(line)
		i += 1
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	for j := range 26 {
		w.Eliminations[j] = *NewPossibilities(w)
		for i := range 5 {
			w.Matches[i][j] = *NewPossibilities(w)
			w.PartialMatches[i][j] = *NewPossibilities(w)
		}
	}

	w.cachePossibilities()
	for i := range 5 {
		for j := range 3 {
			w.intersections[i][j] = NewPossibilities(w)
		}
	}
	return w
}

func (w *WordList) cachePossibilities() {
	// Precompute all the possibilities for each letter in each position.
	// This only needs to be done once, and speeds up several tasks.
	// The primary one is calculating the probability of the next letter based on the prior letters,
	// 	which becomes a simple set intersection of them
	//
	// We can get the probability of a letter in a position with (Matches[pos][letter].length / WORD_LIST_SIZE)
	/*
	Example:
	guess "irate", outcome "Y___G"
	remaining_possibilities = (&(w.PartialMatches[0]['i']))
					.Intersect(&(     w.Eliminations['r']))
					.Intersect(&(     w.Eliminations['a']))
					.Intersect(&(     w.Eliminations['t']))
					.Intersect(&(       w.Matches[4]['e']))
	*/

	// Comments are dereferenced for clarity
	// actual possibilities are stored as indices to the wordlist, not strings.
	for i, word := range w.List {
		// example: "apple"
		letters_in_word := [26]bool{}
		for pos, char := range word {
			// Matches[0]['a'] = ["apple", "aptly", ...]
			// Matches[1]['p'] = ["apple", ..., "spite", ...]
			w.Matches[pos][char].Append(uint16(i))

			// PartialMatches[0,3,4]['p'] = ["apple", ...]
			for k := range word {
				if (k != pos && char != word[k] && 
					!letters_in_word[char]) { // don't append twice on repeat letters

					w.PartialMatches[k][char].Append(uint16(i))
				}
			}
			letters_in_word[char] = true
		}
		// Eliminations[ b,c,d, f,g,hijk mno q...] = ["apple", ...]
		for c := range letters_in_word {
			if !letters_in_word[c] {
				w.Eliminations[c].Append(uint16(i))
			}
		}
	}
}

func (w *WordList) Has(other *Word) bool {
	for _, word := range w.List {
		if word[0] == other[0] && word[1] == other[1] && word[2] == other[2] && word[3] == other[3] && word[4] == other[4] {
			return true
		}
	}
	return false
}

// calculates how much information a guess would provide
// which is number of possibilities eliminated by each outcome, multiplied by the chance of that outcome.
// The chance is calculated letter-by-letter, in order to avoid double-counting
/*
position 0: 9% chance of match (green) elimating 2000 possibilities -> 315
	score += 0.09 * (2000 / WORD_LIST_SIZE)
			11% chance of partial match (yellow) -1000 -> 1315
	score += 0.11 * (1000 / WORD_LIST_SIZE)
			80% chance of elimating 100 possibilities (gray) ...
	position 1: if letter 0 was a match, 14% chance of match elimating 200 possibilities -> 115
		score += 0.09 * 0.14 * (200 / WORD_LIST_SIZE)
		if letter 0 was a match, 16% chance of partial match elimating 100 possibilities -> 215
		score += 0.09 * 0.16 * (100 / WORD_LIST_SIZE)
		...
		position 2: if letter 0 was a match, letter 1 was a match, 20% chance of match elimating 50 possibilities -> 65
			score += 0.09 * 0.14 * 0.20 * (50 / WORD_LIST_SIZE)
	position 1: if letter 0 was a partial match, 10% chance of match elimating 500 possibilities 1315 -> 815
		score += 0.11 * 0.10 * (500 / WORD_LIST_SIZE)
		...
*/
func (w *WordList) ScoreGuess(word *Word, pos int, base_possibilities *Possibilities, debug_prefix string) (total_score float64) {
	letter := word[pos]
	base_possibilities.IntersectInto(w.intersections[pos][0], &w.Matches[pos][letter])
	base_possibilities.IntersectInto(w.intersections[pos][1], &w.PartialMatches[pos][letter])
	base_possibilities.IntersectInto(w.intersections[pos][2], &w.Eliminations[letter])

	modes := []string{"match", "partial", "elimination"}
	for i, mode := range modes {
		count := w.intersections[pos][i].length
		chance := float64(count) / float64(base_possibilities.length)
		score := chance * float64(base_possibilities.length - count) / WORD_LIST_SIZE
		if DEBUG {
			fmt.Printf("%s [%d] = '%c', %s chance %0.2f%% %d -> %d (+%f)\n", debug_prefix, pos, letter + 'a', mode, chance*100, base_possibilities.length, count, score)
		}
		if count > 1 && pos < 4 {
			score += chance * w.ScoreGuess(word, pos + 1, w.intersections[pos][i], debug_prefix + "  ")
		}
		total_score += score
	}

	return total_score
}
