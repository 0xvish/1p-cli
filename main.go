package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/term"
)

//go:embed episodes.json
var embeddedData embed.FS

// Episodes is a map of episode number (string) -> map of label -> URL
type Episodes map[string]map[string]string

// ANSI escape helpers
const (
	hlColor = "\033[7m"  // Reverse video
	reset   = "\033[0m"
	blue    = "\033[1;34m"
	green   = "\033[1;32m"
	yellow  = "\033[1;33m"
	red     = "\033[1;31m"

	hideCursor = "\033[?25l"
	showCursor = "\033[?25h"
)

func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

func loadEpisodes() (Episodes, error) {
	data, err := embeddedData.ReadFile("episodes.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read embedded episodes.json: %w", err)
	}

	var eps Episodes
	if err := json.Unmarshal(data, &eps); err != nil {
		return nil, fmt.Errorf("failed to parse episodes.json: %w", err)
	}
	return eps, nil
}

func getSortedEpisodeNumbers(eps Episodes) []int {
	nums := make([]int, 0, len(eps))
	for k := range eps {
		n, err := strconv.Atoi(k)
		if err == nil {
			nums = append(nums, n)
		}
	}
	sort.Ints(nums)
	return nums
}

// readKey reads a single keypress and returns a normalized string.
// Arrow keys are returned as "up", "down". Enter as "enter". Etc.
func readKey(fd int) string {
	buf := make([]byte, 8)
	n, err := os.Stdin.Read(buf)
	if err != nil || n == 0 {
		return ""
	}

	// Escape sequence
	if buf[0] == 0x1b {
		if n >= 3 && buf[1] == '[' {
			switch buf[2] {
			case 'A':
				return "up"
			case 'B':
				return "down"
			}
		}
		return "esc"
	}

	switch buf[0] {
	case 13, 10: // Enter
		return "enter"
	case 127, 8: // Backspace
		return "backspace"
	case 3: // Ctrl-C
		return "ctrlc"
	}

	return string(buf[:n])
}

// drawMenu displays a scrollable, searchable menu and returns the selected index.
// Returns -1 if the user quits (q/Q/Esc).
func drawMenu(title string, options []string, fd int) int {
	// Build visible indices (all initially)
	visibleIndices := make([]int, len(options))
	for i := range options {
		visibleIndices[i] = i
	}

	selected := 0
	startIdx := 0
	maxVisible := 15
	searchQuery := ""

	for {
		numVisible := len(visibleIndices)

		clearScreen()
		fmt.Printf("%s========================================%s\n", blue, reset)
		fmt.Printf("%s   %s %s\n", blue, title, reset)
		fmt.Printf("%s========================================%s\n", blue, reset)

		if searchQuery != "" {
			fmt.Printf("Filter: %s%s%s\n", yellow, searchQuery, reset)
		} else {
			fmt.Printf("Use %sUP/DOWN/W/S%s to move, %s/%s to search, %sQ%s to go back\n",
				green, reset, green, reset, green, reset)
		}
		fmt.Println("----------------------------------------")

		if numVisible == 0 {
			fmt.Println("   (No matches found)")
		}

		// Calculate scrolling window
		endIdx := startIdx + maxVisible
		if endIdx > numVisible {
			endIdx = numVisible
		}

		for i := startIdx; i < endIdx; i++ {
			originalIdx := visibleIndices[i]
			label := options[originalIdx]

			if i == selected {
				fmt.Printf("%s > %s %s\n", hlColor, label, reset)
			} else {
				fmt.Printf("   %s\n", label)
			}
		}

		// Scroll indicators
		if numVisible > maxVisible {
			fmt.Println("----------------------------------------")
			fmt.Printf("(%d/%d)\n", selected+1, numVisible)
		}

		key := readKey(fd)

		switch key {
		case "up", "w", "W":
			if selected > 0 {
				selected--
				if selected < startIdx {
					startIdx--
				}
			}
		case "down", "s", "S":
			if selected < numVisible-1 {
				selected++
				if selected >= startIdx+maxVisible {
					startIdx++
				}
			}
		case "/":
			// Enter search mode — temporarily show cursor and read line
			fmt.Print(showCursor)
			fmt.Printf("\n%sSearch query: %s", yellow, reset)

			// Read search string character by character
			query := readSearchLine(fd)

			fmt.Print(hideCursor)

			searchQuery = query
			visibleIndices = visibleIndices[:0]

			queryLower := strings.ToLower(searchQuery)
			for i, opt := range options {
				if strings.Contains(strings.ToLower(opt), queryLower) {
					visibleIndices = append(visibleIndices, i)
				}
			}

			selected = 0
			startIdx = 0

		case "enter":
			if numVisible > 0 {
				return visibleIndices[selected]
			}
		case "q", "Q", "esc", "ctrlc":
			return -1
		}
	}
}

// readSearchLine reads input character-by-character in raw mode until Enter is pressed.
func readSearchLine(fd int) string {
	var sb strings.Builder
	buf := make([]byte, 8)

	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			continue
		}
		ch := buf[0]

		if ch == 13 || ch == 10 { // Enter
			fmt.Println()
			break
		}
		if ch == 127 || ch == 8 { // Backspace
			s := sb.String()
			if len(s) > 0 {
				s = s[:len(s)-1]
				sb.Reset()
				sb.WriteString(s)
				// Erase character on screen
				fmt.Print("\b \b")
			}
			continue
		}
		if ch == 0x1b { // Escape — cancel search
			fmt.Println()
			return sb.String()
		}
		if ch == 3 { // Ctrl-C
			fmt.Println()
			return ""
		}
		if ch >= 32 && ch < 127 { // Printable
			sb.WriteByte(ch)
			fmt.Printf("%c", ch)
		}
	}
	return sb.String()
}

func openInVLC(url string) {
	clearScreen()
	fmt.Printf("%sLaunching VLC...%s\n", green, reset)

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", "vlc", url)
	case "darwin":
		cmd = exec.Command("open", "-a", "VLC", url)
	default: // linux etc
		cmd = exec.Command("vlc", url)
	}
	cmd.Start()
}

func openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start()
}

func main() {
	// Put terminal into raw mode
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: cannot set raw mode: %v\n", err)
		os.Exit(1)
	}
	defer term.Restore(fd, oldState)

	// Hide cursor, restore on exit
	fmt.Print(hideCursor)
	defer func() {
		fmt.Print(showCursor)
		clearScreen()
	}()

	// Load embedded episodes
	episodes, err := loadEpisodes()
	if err != nil {
		term.Restore(fd, oldState)
		fmt.Print(showCursor)
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	epNums := getSortedEpisodeNumbers(episodes)

	if len(epNums) == 0 {
		term.Restore(fd, oldState)
		fmt.Print(showCursor)
		fmt.Fprintln(os.Stderr, "No episodes found in data.")
		os.Exit(1)
	}

	// Format display labels
	displayEps := make([]string, len(epNums))
	for i, n := range epNums {
		displayEps[i] = fmt.Sprintf("Episode %d", n)
	}

	// Main loop
	for {
		// Episode selection
		choiceIdx := drawMenu("1P-CLI: EPISODE LIST", displayEps, fd)
		if choiceIdx == -1 {
			clearScreen()
			fmt.Printf("%sBye! 🏴‍☠️%s\r\n", green, reset)
			return
		}

		selectedEp := strconv.Itoa(epNums[choiceIdx])
		epData := episodes[selectedEp]

		// Build link labels and URLs
		for {
			linkLabels := make([]string, 0, len(epData))
			linkURLs := make([]string, 0, len(epData))

			// Sort link labels for consistent ordering
			for label := range epData {
				linkLabels = append(linkLabels, label)
			}
			sort.Strings(linkLabels)

			displayLabels := make([]string, len(linkLabels))
			for i, label := range linkLabels {
				linkURLs = append(linkURLs, epData[label])
				displayLabels[i] = label
			}

			if len(linkLabels) == 0 {
				clearScreen()
				fmt.Printf("%sNo links found for episode %s.%s\r\n", red, selectedEp, reset)
				// Wait for a keypress
				readKey(fd)
				break
			}

			// Link selection
			linkIdx := drawMenu(fmt.Sprintf("EPISODE %s LINKS", selectedEp), displayLabels, fd)
			if linkIdx == -1 {
				break // Back to episode list
			}

			selectedURL := linkURLs[linkIdx]

			// Action menu
			actions := []string{"Play in VLC", "Open in Browser", "Show URL", "Copy URL"}
			actionIdx := drawMenu(fmt.Sprintf("ACTION: %s", linkLabels[linkIdx]), actions, fd)

			switch actionIdx {
			case -1:
				continue
			case 0: // Play in VLC
				openInVLC(selectedURL)
				clearScreen()
				fmt.Printf("%sVLC launched! Press any key to continue...%s\r\n", green, reset)
				readKey(fd)
			case 1: // Open in Browser
				openURL(selectedURL)
				clearScreen()
				fmt.Printf("%sBrowser opened! Press any key to continue...%s\r\n", green, reset)
				readKey(fd)
			case 2: // Show URL
				clearScreen()
				fmt.Printf("%sURL:%s\r\n", blue, reset)
				fmt.Printf("%s\r\n\r\n", selectedURL)
				fmt.Printf("Press any key to continue...\r\n")
				readKey(fd)
			case 3: // Copy URL
				copyToClipboard(selectedURL)
				clearScreen()
				fmt.Printf("%sURL copied to clipboard! Press any key to continue...%s\r\n", green, reset)
				readKey(fd)
			}
		}
	}
}

func copyToClipboard(text string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "echo|set /p="+text+"|clip")
	case "darwin":
		cmd = exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(text)
	default:
		cmd = exec.Command("xclip", "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
	}
	cmd.Run()
}
