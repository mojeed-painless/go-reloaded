package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	// 1. Argument Validation
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input.txt> <output.txt>")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// 2. Read Input
	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	// 3. Process Text
	text := string(content)
	words := strings.Fields(text)

	// Phase A: Handle (hex), (bin), and Case Tags
	words = processTags(words)

	// Join back to string for Punctuation and Grammar passes
	result := strings.Join(words, " ")

	// Phase B: Fix Punctuation Spacing
	result = fixPunctuation(result)

	// Phase C: Fix Quotes (' word ')
	result = fixQuotes(result)

	// Phase D: Fix Articles (a -> an)
	result = fixArticles(result)

	// 4. Write Output
	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		return
	}
}

// processTags handles (hex), (bin), (up), (low), (cap) and their numbered versions
func processTags(words []string) []string {
	for i := 0; i < len(words); i++ {
		word := words[i]

		switch {
		case word == "(hex)":
			if i > 0 {
				val, _ := strconv.ParseInt(words[i-1], 16, 64)
				words[i-1] = fmt.Sprint(val)
			}
			words = append(words[:i], words[i+1:]...)
			i--

		case word == "(bin)":
			if i > 0 {
				val, _ := strconv.ParseInt(words[i-1], 2, 64)
				words[i-1] = fmt.Sprint(val)
			}
			words = append(words[:i], words[i+1:]...)
			i--

		case word == "(up)":
			if i > 0 {
				words[i-1] = strings.ToUpper(words[i-1])
			}
			words = append(words[:i], words[i+1:]...)
			i--

		case word == "(low)":
			if i > 0 {
				words[i-1] = strings.ToLower(words[i-1])
			}
			words = append(words[:i], words[i+1:]...)
			i--

		case word == "(cap)":
			if i > 0 {
				words[i-1] = strings.Title(strings.ToLower(words[i-1]))
			}
			words = append(words[:i], words[i+1:]...)
			i--

		case strings.HasPrefix(word, "(up,") || strings.HasPrefix(word, "(low,") || strings.HasPrefix(word, "(cap,"):
			// Extract number from "(tag, n)"
			countStr := strings.TrimRight(words[i+1], ")")
			count, _ := strconv.Atoi(countStr)

			start := i - count
			if start < 0 {
				start = 0
			}

			for j := start; j < i; j++ {
				if strings.Contains(word, "up") {
					words[j] = strings.ToUpper(words[j])
				} else if strings.Contains(word, "low") {
					words[j] = strings.ToLower(words[j])
				} else {
					words[j] = strings.Title(strings.ToLower(words[j]))
				}
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
	}
	return words
}

func fixPunctuation(s string) string {
	// Close space before: "word , " -> "word, "
	re := regexp.MustCompile(`\s+([.,!?:;]+)`)
	s = re.ReplaceAllString(s, "$1")

	// Add space after if missing: "word,next" -> "word, next"
	// But not for groups like "..."
	re2 := regexp.MustCompile(`([.,!?:;]+)([^.\s])`)
	s = re2.ReplaceAllString(s, "$1 $2")

	return s
}

func fixQuotes(s string) string {
	// This regex finds ' word ' and tightens it to 'word'
	re := regexp.MustCompile(`'\s+(.*?)\s+'`)
	return re.ReplaceAllString(s, "'$1'")
}

func fixArticles(s string) string {
	words := strings.Fields(s)
	for i := 0; i < len(words)-1; i++ {
		lowWord := strings.ToLower(words[i])
		if lowWord == "a" || lowWord == "an" {
			nextWord := strings.ToLower(words[i+1])
			firstLetter := string(nextWord[0])

			// Check if next word starts with vowel or 'h'
			if strings.ContainsAny(firstLetter, "aeiouh") {
				if lowWord == "a" {
					if words[i] == "A" {
						words[i] = "An"
					} else {
						words[i] = "an"
					}
				}
			} else {
				if lowWord == "an" {
					if words[i] == "An" {
						words[i] = "A"
					} else {
						words[i] = "a"
					}
				}
			}
		}
	}
	return strings.Join(words, " ")
}
