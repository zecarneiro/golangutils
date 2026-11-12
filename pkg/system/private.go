package system

import (
	"fmt"
	"golangutils/pkg/console"
	"golangutils/pkg/logic"
	"golangutils/pkg/platform"
	"golangutils/pkg/str"
	"regexp"
)

var (
	vbsRunnerTemplate = `Dim WinScriptHost
Set WinScriptHost = CreateObject("WScript.Shell")
WinScriptHost.Run """%s""", %d, False
Set WinScriptHost = Nothing
`
	bootEntryLinuxTemplate = `[Desktop Entry]
Type=Application
Name=%s
Exec=%s
Hidden=false
NoDisplay=true
X-GNOME-Autostart-enabled=true
`
)

func getPwshCmd() string {
	cmdPwsh, err := console.Which(logic.Ternary(platform.IsWindows(), "powershell.exe", "powershell"))
	if err != nil || cmdPwsh == "" {
		cmdPwsh = "powershell"
	}
	return cmdPwsh
}

func validateBootAndRunnerAppName(name string) error {
	re := regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	if str.IsEmpty(name) || !re.MatchString(name) {
		return fmt.Errorf("Invalid given name!. Name must not be empty and accept only A-Z, a-z, 0-9, - and _")
	}
	return nil
}
