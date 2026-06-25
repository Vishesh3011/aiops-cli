package approval

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RequestApproval(rec string) (bool, error) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("AI-generated Incident Responde Recommendation")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println(rec)
	fmt.Println(strings.Repeat("=", 60))

	fmt.Println("\nExecute this recommendation? [y/N]:")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	ip := strings.TrimSpace(strings.ToLower(scanner.Text()))
	if err := scanner.Err(); err != nil {
		return false, fmt.Errorf("failed to read input from cli: %w", err)
	}
	return ip == "y" || ip == "yes", nil
}
