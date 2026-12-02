package ui

import (
	"bufio"
	"fmt"
	"strings"
	"time"

	"tg-dlp_GUI/internal/platform"
	"tg-dlp_GUI/internal/progress"
)

// captureCommandOutput runs a short, non-interactive tg-dlp command in the same
// pseudo-terminal environment used by normal tasks and returns its output.
func captureCommandOutput(exePath string, args []string) (string, error) {
	pty, err := platform.StartPTY(exePath, args)
	if err != nil {
		return "", fmt.Errorf("start tg-dlp: %w", err)
	}
	var output strings.Builder
	scanDone := make(chan struct{})
	go func() {
		defer close(scanDone)
		scanner := bufio.NewScanner(pty)
		scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
		scanner.Split(progress.ScanCRorLF)
		for scanner.Scan() {
			line := strings.TrimSpace(progress.StripANSI(string(scanner.Bytes())))
			if line != "" {
				output.WriteString(line)
				output.WriteByte('\n')
			}
		}
		if err := scanner.Err(); err != nil {
			// သင့်လိုအပ်ချက်အရ error ကို ကိုင်တွယ်ပါ၊ ဥပမာ log မှတ်တမ်းတင်ခြင်း သို့မဟုတ် အသုံးပြုသူကို အသိပေးခြင်း
			fmt.Printf("Error reading pty: %v\n", err)
		}
	}()

	exitCode, waitErr := pty.Wait()
	select {
	case <-scanDone:
	case <-time.After(500 * time.Millisecond):
		_ = pty.Close()
		<-scanDone
	}
	_ = pty.Close()

	text := strings.TrimSpace(output.String())
	if waitErr != nil {
		return text, waitErr
	}
	if exitCode != 0 {
		return text, fmt.Errorf("tg-dlp exited with code %d", exitCode)
	}
	return text, nil
}
