//go:build windows

package system

import (
	"fmt"
	"syscall"

	"golangutils/pkg/enums"
	"golangutils/pkg/file"
	"golangutils/pkg/models"
	"golangutils/pkg/platform"
	"golangutils/pkg/str"

	"golang.org/x/sys/windows/registry"
)

func IsAdmin() bool {
	if platform.IsWindows() {
		shell32 := syscall.NewLazyDLL("shell32.dll")
		isUserAnAdmin := shell32.NewProc("IsUserAnAdmin")
		r1, _, _ := isUserAnAdmin.Call()
		return r1 != 0
	}
	return false
}

func GetDesketopEnv() enums.DesktopEnvType {
	if !platform.IsWindows() {
		return enums.UnknownDE
	}
	return enums.WindowsDE
}

func GetRegeditValueStr(regPath string, typeRegedit enums.RegistryType, keyName string) string {
	var typeRegeditKey registry.Key
	switch typeRegedit {
	case enums.CLASSES_ROOT:
		typeRegeditKey = registry.CLASSES_ROOT
	case enums.CURRENT_USER:
		typeRegeditKey = registry.CURRENT_USER
	case enums.LOCAL_MACHINE:
		typeRegeditKey = registry.LOCAL_MACHINE
	case enums.USERS:
		typeRegeditKey = registry.USERS
	}
	k, err := registry.OpenKey(typeRegeditKey, regPath, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	value, _, _ := k.GetStringValue(keyName)
	return value
}

func CreateVisualBasicScript(name string, command string, waitToCommandEnd bool, destDir string) (string, error) {
	if err := validateBootAndRunnerAppName(name); err != nil {
		return "", err
	}
	if str.IsEmpty(command) {
		return "", fmt.Errorf("Command is required")
	}
	waitInt := 0
	if waitToCommandEnd {
		waitInt = 1
	}
	outputPath := file.JoinPath(destDir, fmt.Sprintf("%s.vbs", name))
	content := fmt.Sprintf(vbsRunnerTemplate, command, waitInt)
	fileConfig := models.FileWriterConfig{
		File:        outputPath,
		Data:        content,
		IsAppend:    false,
		WithUtf8BOM: false,
	}
	if err := file.WriteFile(fileConfig); err != nil {
		return "", err
	}
	return outputPath, nil
}
