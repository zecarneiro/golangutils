package console

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"golangutils/pkg/common"
	"golangutils/pkg/logger"
	"golangutils/pkg/logic"
	"golangutils/pkg/platform"
	"golangutils/pkg/str"

	"golang.org/x/term"
)

func Confirm(message string, isNoDefault bool) bool {
	yesNoMsg := "[y/N]"
	if !isNoDefault {
		yesNoMsg = "[Y/n]"
	}
	response := ReadUserInput(fmt.Sprintf("%s %s: ", message, yesNoMsg))
	if response == "Y" || response == "y" {
		return true
	} else if len(response) == 0 {
		return logic.Ternary(isNoDefault, false, true)
	}
	return false
}

func HasArgs() bool {
	argsWithoutProg := os.Args[1:]
	return len(argsWithoutProg) > 0
}

func GetArgsList() []string {
	if HasArgs() {
		return os.Args[1:]
	}
	return []string{}
}

func CountArgs() int {
	return len(GetArgsList())
}

func PauseWithMsg(message string) {
	if len(message) == 0 {
		message = "Press Enter to continue..."
	}
	fmt.Print(message)
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n') // waits for Enter
}

func Pause() {
	PauseWithMsg("")
}

func WhichIgnoreError(cmd string) string {
	bin, err := Which(cmd)
	if err != nil {
		return cmd
	}
	return bin
}

func Which(cmd string) (string, error) {
	if str.IsEmpty(cmd) {
		return "", nil
	}
	path, err := exec.LookPath(cmd)
	if err != nil {
		return "", err
	}
	return path, nil
}

func WhichByCmds(cmds []string) (string, []error) {
	var errors []error
	for _, cmd := range cmds {
		result, err := Which(cmd)
		if err != nil {
			errors = append(errors, err)
		} else {
			if len(result) > 0 {
				return result, nil
			}
		}

	}
	return "", errors
}

func CmdExists(cmd string) bool {
	bin := WhichIgnoreError(cmd)
	return !str.IsEmpty(bin)
}

func WaitForAnyKeyPressed(message string) {
	logger.WithKeepLine(true)
	logger.Log(message)
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func Clear() {
	var cmd *exec.Cmd
	var err error
	if platform.IsWindows() {
		cmd = exec.Command("cmd", "/c", "cls")
	} else if platform.IsLinux() {
		cmd = exec.Command("clear")
	} else {
		// Fallback for others systems using ANSI
		os.Stdout.WriteString("\x1b[H\x1b[2J")
	}
	if cmd != nil {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err = cmd.Run()
	}
	if err != nil || cmd == nil {
		os.Stdout.WriteString("\x1b[H\x1b[2J")
	}
}

func ReadUserInputWithErrorMsg(prompt string, errMsg string) string {
	if str.IsEmpty(errMsg) {
		errMsg = "Error on read the input. Please, try again"
	}
	for {
		if !str.IsEmpty(prompt) {
			fmt.Print(prompt)
		}
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				logger.Error(fmt.Errorf("%s: %w", errMsg, err))
				continue
			}
			return ""
		}
		return strings.TrimSpace(scanner.Text())
	}
}

func ReadUserInput(prompt string) string {
	return ReadUserInputWithErrorMsg(prompt, "")
}

func ReadBashUserInput(message string) string {
	bashPath := WhichIgnoreError("bash")
	script := `read -e user_input; echo "$user_input"`
	if str.IsEmpty(bashPath) {
		bashPath = "/bin/bash"
	}
	if !str.IsEmpty(message) {
		fmt.Printf(`%s: `, message)
	}
	cmdResult := common.PrepareExecCommand(exec.Command(bashPath, "-c", script), false)
	cmdResult.Stdin = os.Stdin
	cmdResult.Stderr = os.Stderr
	output, err := cmdResult.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func WaitOrCancel() (bool, error) {
	return WaitOrCancelByTime(5)
}

func WaitOrCancelByTime(timeToWait int) (bool, error) {
	wasCancel := false
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return wasCancel, fmt.Errorf("Unable to configure terminal: %s", err)
	}
	defer term.Restore(fd, oldState)
	keyPressed := make(chan byte, 1)
	go func() {
		var key [1]byte
		_, err := os.Stdin.Read(key[:])
		if err == nil {
			keyPressed <- key[0]
		}
	}()
	for i := timeToWait; i >= 1; i-- {
		fmt.Printf("\r(Press ENTER to continue or others to CANCEL) Continue in %d... ", i)
		select {
		case key := <-keyPressed:
			fmt.Print("\r\x1b[2K")
			if key != '\r' && key != '\n' {
				wasCancel = true
			}
			return wasCancel, nil
		case <-time.After(time.Second):
		}
	}
	fmt.Print("\r\x1b[2K")
	return wasCancel, nil
}
