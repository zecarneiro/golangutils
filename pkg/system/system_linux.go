//go:build linux

package system

import (
	"fmt"
	"os"
	"strings"

	"golangutils/pkg/common"
	"golangutils/pkg/enums"
	"golangutils/pkg/env"
	"golangutils/pkg/file"
	"golangutils/pkg/platform"
	"golangutils/pkg/str"
)

func IsAdmin() bool {
	if platform.IsLinux() {
		return os.Geteuid() == 0
	}
	return false
}

func GetDesketopEnv() enums.DesktopEnvType {
	desktopEnv := enums.UnknownDE
	if !platform.IsLinux() {
		return desktopEnv
	}
	envDEArr := env.Get("XDG_CURRENT_DESKTOP")
	if len(envDEArr) <= 0 || len(envDEArr) > 2 {
		return desktopEnv
	}
	for _, envDE := range envDEArr {
		if str.Contains(envDE, enums.GnomeDE.String(), true) {
			desktopEnv = enums.GnomeDE
		} else if str.Contains(envDEArr[0], enums.KdeDE.String(), true) {
			desktopEnv = enums.KdeDE
		}
		if !enums.UnknownDE.Equals(desktopEnv) {
			break
		}
	}
	return desktopEnv
}

func GetRegeditValueStr(regPath string, typeRegedit enums.RegistryType, keyName string) string {
	return ""
}

func CreateVisualBasicScript(name string, command string, waitToCommandEnd bool, workingDir string) (string, error) {
	return "", nil
}

func GetExecDataFromDesktopFile(desktopFile string) (string, error) {
	data := ""
	if !file.IsFile(desktopFile) {
		return data, fmt.Errorf("Invalid given .desktop file: %s", desktopFile)
	}
	readDataFunc := func(line string) {
		const execKey = "Exec="
		if str.IsEmpty(data) && strings.HasPrefix(line, execKey) {
			replacer := map[string]string{execKey: ""}
			for _, keyToRemove := range common.GetLinuxDesktopFileFieldCodes() {
				replacer[keyToRemove] = ""
			}
			data = str.StringReplaceAll(line, replacer)
		}
	}
	if err := file.ReadFileLineByLine(desktopFile, readDataFunc); err != nil {
		return "", err
	}
	return data, nil
}
