package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const (
	apiBaseURL = "http://localhost:8080/api"
)

var rootCmd = &cobra.Command{
	Use:   "workmate",
	Short: "Workmate CLI - Manage OCR snippets",
	Long:  "A CLI tool for managing OCR snippets and screenshots",
}

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add screenshot from clipboard to queue",
	Run:   runAdd,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List snippets",
	Run:   runList,
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show queue status",
	Run:   runStatus,
}

var viewCmd = &cobra.Command{
	Use:   "view <id>",
	Short: "View snippet details and text",
	Args:  cobra.ExactArgs(1),
	Run:   runView,
}

var selectCmd = &cobra.Command{
	Use:   "select <id>",
	Short: "Select completed snippet (copy to clipboard)",
	Args:  cobra.ExactArgs(1),
	Run:   runSelect,
}

var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete snippet",
	Args:  cobra.ExactArgs(1),
	Run:   runDelete,
}

func init() {
	listCmd.Flags().StringP("status", "s", "", "Filter by status (pending, processing, completed, failed)")
	listCmd.Flags().IntP("limit", "l", 0, "Limit number of results")

	rootCmd.AddCommand(addCmd, listCmd, statusCmd, viewCmd, selectCmd, deleteCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runAdd(cmd *cobra.Command, args []string) {
	resp, err := http.Post(apiBaseURL+"/snippets", "application/json", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to connect to API server. Is the system tray app running?\n")
		fmt.Fprintf(os.Stderr, "Error details: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error: %s\n", string(body))
		os.Exit(1)
	}

	var snippet map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&snippet); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to decode response: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Screenshot added to queue\n")
	fmt.Printf("  ID: %s\n", snippet["id"])
	fmt.Printf("  Status: %s\n", snippet["status"])
}

func runList(cmd *cobra.Command, args []string) {
	status, _ := cmd.Flags().GetString("status")
	limit, _ := cmd.Flags().GetInt("limit")

	url := apiBaseURL + "/snippets"
	var params []string
	if status != "" {
		params = append(params, "status="+status)
	}
	if limit > 0 {
		params = append(params, "limit="+strconv.Itoa(limit))
	}
	if len(params) > 0 {
		url += "?" + strings.Join(params, "&")
	}

	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to connect to API server. Is the system tray app running?\n")
		fmt.Fprintf(os.Stderr, "Error details: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error: %s\n", string(body))
		os.Exit(1)
	}

	var snippets []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&snippets); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to decode response: %v\n", err)
		os.Exit(1)
	}

	if len(snippets) == 0 {
		fmt.Println("No snippets found")
		return
	}

	// Print table header
	fmt.Printf("%-8s %-12s %-10s %-20s %s\n", "ID", "Status", "Text Len", "Created", "Preview")
	fmt.Println(strings.Repeat("-", 80))

	// Print snippets
	for _, s := range snippets {
		id := fmt.Sprintf("%v", s["id"])
		if len(id) > 8 {
			id = id[:8]
		}
		status := fmt.Sprintf("%v", s["status"])
		text := ""
		if s["text"] != nil {
			text = fmt.Sprintf("%v", s["text"])
		}
		textLen := len(text)
		created := ""
		if s["created_at"] != nil {
			created = formatTime(fmt.Sprintf("%v", s["created_at"]))
		}
		preview := ""
		if textLen > 0 {
			preview = text
			if len(preview) > 40 {
				preview = preview[:40] + "..."
			}
		} else {
			preview = "-"
		}

		fmt.Printf("%-8s %-12s %-10d %-20s %s\n", id, status, textLen, created, preview)
	}

	// Interactive selection for completed snippets
	completed := filterCompleted(snippets)
	if len(completed) > 0 {
		fmt.Printf("\n%d completed snippet(s) available. Select one? (y/n): ", len(completed))
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))

		if answer == "y" || answer == "yes" {
			fmt.Println("\nCompleted snippets:")
			for i, s := range completed {
				id := fmt.Sprintf("%v", s["id"])
				preview := ""
				if s["text"] != nil {
					text := fmt.Sprintf("%v", s["text"])
					preview = text
					if len(preview) > 50 {
						preview = preview[:50] + "..."
					}
				}
				fmt.Printf("  %d. [%s] %s\n", i+1, id[:8], preview)
			}

			fmt.Print("Enter number to select: ")
			choice, _ := reader.ReadString('\n')
			choice = strings.TrimSpace(choice)
			idx, err := strconv.Atoi(choice)
			if err == nil && idx > 0 && idx <= len(completed) {
				selectedID := fmt.Sprintf("%v", completed[idx-1]["id"])
				selectSnippet(selectedID)
			} else {
				fmt.Println("Invalid selection")
			}
		}
	}
}

func runStatus(cmd *cobra.Command, args []string) {
	resp, err := http.Get(apiBaseURL + "/status")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to connect to API server. Is the system tray app running?\n")
		fmt.Fprintf(os.Stderr, "Error details: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error: %s\n", string(body))
		os.Exit(1)
	}

	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to decode response: %v\n", err)
		os.Exit(1)
	}

	status, ok := response["status"].(map[string]interface{})
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: Invalid response format\n")
		os.Exit(1)
	}

	avgTime, _ := response["avg_processing_time"].(float64)

	fmt.Println("Queue Status:")
	fmt.Println(strings.Repeat("-", 50))
	
	// Print table header
	fmt.Printf("%-15s %-10s\n", "Status", "Count")
	fmt.Println(strings.Repeat("-", 50))
	
	total := 0
	statusOrder := []string{"pending", "processing", "completed", "failed"}
	for _, s := range statusOrder {
		if countVal, exists := status[s]; exists {
			count := int(countVal.(float64))
			if count > 0 {
				fmt.Printf("%-15s %-10d\n", s, count)
				total += count
			}
		}
	}
	
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("%-15s %-10d\n", "Total", total)
	
	if avgTime > 0 {
		fmt.Println(strings.Repeat("-", 50))
		fmt.Printf("Average Processing Time: %.2f seconds\n", avgTime)
	}
}

func runView(cmd *cobra.Command, args []string) {
	id := args[0]

	resp, err := http.Get(apiBaseURL + "/snippets/" + id)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to connect to API server. Is the system tray app running?\n")
		fmt.Fprintf(os.Stderr, "Error details: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		fmt.Fprintf(os.Stderr, "Error: Snippet not found\n")
		os.Exit(1)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error: %s\n", string(body))
		os.Exit(1)
	}

	var snippet map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&snippet); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to decode response: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Snippet Details:\n")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("ID: %v\n", snippet["id"])
	fmt.Printf("Status: %v\n", snippet["status"])
	fmt.Printf("Created: %s\n", formatTime(fmt.Sprintf("%v", snippet["created_at"])))
	if snippet["completed_at"] != nil {
		fmt.Printf("Completed: %s\n", formatTime(fmt.Sprintf("%v", snippet["completed_at"])))
	}
	if snippet["error_message"] != nil && snippet["error_message"] != "" {
		fmt.Printf("Error: %v\n", snippet["error_message"])
	}

	// Get text
	textResp, err := http.Get(apiBaseURL + "/snippets/" + id + "/text")
	if err == nil && textResp.StatusCode == http.StatusOK {
		text, _ := io.ReadAll(textResp.Body)
		textResp.Body.Close()
		if len(text) > 0 {
			fmt.Printf("\nExtracted Text:\n")
			fmt.Println(strings.Repeat("-", 50))
			fmt.Println(string(text))
		} else {
			fmt.Println("\nNo text extracted yet")
		}
	}
}

func runSelect(cmd *cobra.Command, args []string) {
	id := args[0]
	selectSnippet(id)
}

func runDelete(cmd *cobra.Command, args []string) {
	id := args[0]

	req, err := http.NewRequest("DELETE", apiBaseURL+"/snippets/"+id, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to create request: %v\n", err)
		os.Exit(1)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to connect to API server. Is the system tray app running?\n")
		fmt.Fprintf(os.Stderr, "Error details: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		fmt.Fprintf(os.Stderr, "Error: Snippet not found\n")
		os.Exit(1)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error: %s\n", string(body))
		os.Exit(1)
	}

	fmt.Printf("✓ Snippet %s deleted\n", id)
}

func selectSnippet(id string) {
	req, err := http.NewRequest("POST", apiBaseURL+"/snippets/"+id+"/select", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to create request: %v\n", err)
		os.Exit(1)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to connect to API server. Is the system tray app running?\n")
		fmt.Fprintf(os.Stderr, "Error details: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		fmt.Fprintf(os.Stderr, "Error: Snippet not found\n")
		os.Exit(1)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error: %s\n", string(body))
		os.Exit(1)
	}

	fmt.Printf("✓ Text from snippet %s copied to clipboard\n", id)
}

func filterCompleted(snippets []map[string]interface{}) []map[string]interface{} {
	var completed []map[string]interface{}
	for _, s := range snippets {
		if s["status"] == "completed" {
			completed = append(completed, s)
		}
	}
	return completed
}

func formatTime(timeStr string) string {
	// Try to parse RFC3339 format
	if t, err := time.Parse(time.RFC3339, timeStr); err == nil {
		return t.Format("2006-01-02 15:04:05")
	}
	// Return as-is if parsing fails
	return timeStr
}
