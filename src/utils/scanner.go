package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func isFileType(path string) bool {
	stat, err := os.Stat(path)

	if err != nil {
		fmt.Println("Error checking file:", err)
		return false
	}

	return !stat.IsDir()
}

func peruse(locations []string) []string {
	var filePaths []string
	for _, filepath := range locations {

		switch isFile := isFileType(filepath); isFile {
		case true:
			filePaths = append(filePaths, filepath)
		case false:
			// Handle directory traversal here
			files, err := os.ReadDir(filepath)

			if err != nil {
				fmt.Println("Error reading directory:", err)
				continue
			}

			for _, file := range files {
				if !file.IsDir() {
					filePaths = append(filePaths, fmt.Sprintf("%s/%s", filepath, file))
				}
			}
		}
	}
	return filePaths
}

func scanFile(filePath string, ch chan string, isLast bool) {
	file, err := os.Open(filePath)
	var countData = make(map[string]int)

	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		countData[strings.ToLower(scanner.Text())]++
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error scanning file:", err)
	}

	if isLast {
		close(ch)
	}
}

func Scanner(workers int, depth int, locations []string) {
	ch := make(chan string, workers)
	filePaths := peruse(locations)

	for i, filePath := range filePaths {
		go scanFile(filePath, ch, i == len(filePaths)-1)
	}

}
