//go:build windows

package platform

import (
	"context"
	"os/exec"
	"sync"
	"syscall"

	conpty "github.com/EgeBalci/conpty-go"
)

type winPTY struct {
	c *conpty.ConPty

	closeOnce sync.Once
	closeErr  error
}

func StartPTY(exePath string, args []string) (PTYSession, error) {
	c, err := conpty.Start(
		BuildCommandLine(exePath, args),
		conpty.ConPtyDimensions(160, 40),
	)
	if err != nil {
		return nil, err
	}
	return &winPTY{c: c}, nil
}

func (p *winPTY) Read(b []byte) (int, error) { return p.c.Read(b) }

func (p *winPTY) Write(b []byte) (int, error) { return p.c.Write(b) }

func (p *winPTY) Wait() (int, error) {
	code, err := p.c.Wait(context.Background())
	return int(code), err
}

// Interrupt sends Ctrl+C (ETX) through the pseudo console.
func (p *winPTY) Interrupt() {
	_, _ = p.c.Write([]byte{0x03})
}

// Kill terminates the process attached to this ConPTY. The pinned
// conpty-go version does not expose the child PID, so avoid taskkill /IM:
// that could terminate unrelated tg-dlp instances. Closing the ConPTY is
// documented by conpty-go to terminate its attached process.
func (p *winPTY) Kill() {
	_ = p.Close()
}

// HideConsole stops Windows from flashing a console window when a console
// program (tg-dlp, taskkill) is started from this GUI app.
func HideConsole(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}

func (p *winPTY) Close() error {
	p.closeOnce.Do(func() {
		p.closeErr = p.c.Close()
	})
	return p.closeErr
}

// RunInTerminal opens a new console window running tg-dlp (login / accounts).
func RunInTerminal(exePath string, args []string) error {
	// "start /wait" blocks until the window is closed, so the caller knows when the
	// task is finished; "pause & exit" keeps the result readable, then closes the window.
	line := BuildCommandLine(exePath, args) + " & echo. & pause & exit"
	cmd := exec.Command("cmd.exe", "/c", "start", "/wait", "cmd.exe", "/k", line)
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Wait()
	return nil
}
