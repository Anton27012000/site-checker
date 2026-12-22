package cli

import (
	"fmt"
	"site-checker/internal/checker"
)

func PrintResults(results []checker.Result) {
	successCount := 0

	for _, result := range results {
		fmt.Printf("%s - ", result.URL)

		if result.Err != nil {
			fmt.Printf("Error: %v\n", result.Err)
			continue
		}
		fmt.Printf("HTTP Status: %d\n", result.StatusCode)

		if result.StatusCode >= 200 && result.StatusCode < 300 {
			successCount++
		}
	}

	fmt.Printf("Successfully opened: %d/%d\n", successCount, len(results))
}
