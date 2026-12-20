package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	alphabet    = "abcdefghijklmnopqrstuvwxyz"
	wordsPerRow = 10
)

func main() {
	executable, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	input := bufio.NewScanner(os.Stdin)
	outputPath := filepath.Join(filepath.Dir(executable), "output.txt")
	if err := run(input, os.Stdout, outputPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		fmt.Print("\nPress Enter to exit...")
		input.Scan()
	}
}

func run(input *bufio.Scanner, output io.Writer, outputPath string) error {
	fmt.Fprint(output, "=== Pro Guard Dictionary Generator ===\n\n")

	const positiveInteger = "Invalid value. Enter a positive integer."
	count, err := readInt(input, output, "How many combinations to generate? ", 1, positiveInteger)
	if err != nil {
		return err
	}
	minLength, err := readInt(input, output, "Minimum word length? ", 1, positiveInteger)
	if err != nil {
		return err
	}
	maxLength, err := readInt(input, output, "Maximum word length? ", minLength,
		fmt.Sprintf("Invalid value. Must be >= %d.", minLength))
	if err != nil {
		return err
	}
	if !hasCapacity(count, minLength, maxLength) {
		return fmt.Errorf("cannot generate %d unique words with lengths %d-%d", count, minLength, maxLength)
	}

	fmt.Fprintf(output, "\nGenerating %d unique words (length %d-%d)...\n", count, minLength, maxLength)
	if err := writeDictionary(outputPath, count, minLength, maxLength); err != nil {
		return fmt.Errorf("save dictionary: %w", err)
	}
	fmt.Fprintf(output, "\nDone! %d words saved to:\n%s\n", count, outputPath)
	return nil
}

func readInt(input *bufio.Scanner, output io.Writer, prompt string, minimum int, invalid string) (int, error) {
	for {
		fmt.Fprint(output, prompt)
		if !input.Scan() {
			if err := input.Err(); err != nil {
				return 0, err
			}
			return 0, io.ErrUnexpectedEOF
		}
		value, err := strconv.ParseInt(strings.TrimSpace(input.Text()), 10, 32)
		if err == nil && value >= int64(minimum) {
			return int(value), nil
		}
		fmt.Fprintln(output, invalid)
	}
}

// Each length has 26 choices for the first letter and 52 for each later letter.
func hasCapacity(count, minLength, maxLength int) bool {
	remaining, variants := count, len(alphabet)
	for length := 1; ; length++ {
		if length >= minLength {
			if variants >= remaining {
				return true
			}
			remaining -= variants
		}
		if length == maxLength {
			return false
		}
		if variants > (remaining-1)/(2*len(alphabet)) {
			// The next length already covers the remainder, as does any later length.
			return true
		}
		variants *= 2 * len(alphabet)
	}
}

func writeDictionary(path string, count, minLength, maxLength int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	writer := bufio.NewWriter(file)
	err = writeWords(writer, count, minLength, maxLength)
	if err == nil {
		err = writer.Flush()
	}
	return errors.Join(err, file.Close())
}

func writeWords(output *bufio.Writer, count, minLength, maxLength int) error {
	const border = "# +----------------------------------+\n"
	const header = border +
		"# |    Pro Guard Keygen  -  By Mk    |\n" +
		border +
		"# Words: %d  |  Length: %d-%d\n\n"
	if _, err := fmt.Fprintf(output, header, count, minLength, maxLength); err != nil {
		return err
	}

	generated := make(map[string]struct{})
	var word []byte
	for len(generated) < count {
		length := minLength + rand.IntN(maxLength-minLength+1)
		if cap(word) < length {
			word = make([]byte, length)
		} else {
			word = word[:length]
		}
		word[0] = alphabet[rand.IntN(len(alphabet))]
		for i := 1; i < length; i++ {
			letter := alphabet[rand.IntN(len(alphabet))]
			if rand.Float64() < 0.40 {
				letter -= 'a' - 'A'
			}
			word[i] = letter
		}
		if _, exists := generated[string(word)]; exists {
			continue
		}
		generated[string(word)] = struct{}{}

		if _, err := output.Write(word); err != nil {
			return err
		}
		separator := byte(' ')
		if n := len(generated); n%wordsPerRow == 0 || n == count {
			separator = '\n'
		}
		if err := output.WriteByte(separator); err != nil {
			return err
		}
	}
	return nil
}
