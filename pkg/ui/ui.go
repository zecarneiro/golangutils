package ui

import (
	"fmt"
	"golangutils/pkg/file"
	"golangutils/pkg/models"
	"golangutils/pkg/str"

	"github.com/ncruces/zenity"
)

func notify(title string, message string, icon zenity.Option) error {
	return processZenityError(zenity.Notify(fmt.Sprintf("%s\n%s", title, message), icon))
}

func getIcon(icon string, iconAlternative zenity.DialogIcon) zenity.Option {
	if file.IsFile(icon) {
		return zenity.Icon(icon)
	}
	return iconAlternative
}

func getTitle(typeTitle string, title string) string {
	if str.IsEmpty(title) {
		return typeTitle
	}
	return fmt.Sprintf("%s - %s", typeTitle, title)
}

func InfoNofity(title string, message string, icon string) error {
	return notify(getTitle("Information", title), message, getIcon(icon, zenity.InfoIcon))
}

func WarnNofity(title string, message string, icon string) error {
	return notify(getTitle("Warn", title), message, getIcon(icon, zenity.WarningIcon))
}

func ErrorNofity(title string, message string, icon string) error {
	return notify(getTitle("Error", title), message, getIcon(icon, zenity.ErrorIcon))
}

func OkNofity(title string, message string, icon string) error {
	return notify(getTitle("Success", title), message, getIcon(icon, zenity.NoIcon))
}

func SelectFileWithFilters(title string, filters zenity.FileFilters) models.Response[string] {
	response := models.Response[string]{Data: "", Error: nil}
	selectedFilePath, err := zenity.SelectFile(zenity.Title(title), filters)
	err = processZenityError(err)
	if err != nil {
		response.Error = err
	} else {
		if file.IsFile(selectedFilePath) {
			response.Data = selectedFilePath
		} else {
			response.Error = fmt.Errorf(`Accept file only`)
		}
	}
	return response
}

func SelectFile(title string) models.Response[string] {
	return SelectFileWithFilters(title, zenity.FileFilters{{Name: "All Files", Patterns: []string{"*"}}})
}

func SelectFolder(title string) models.Response[string] {
	response := models.Response[string]{Data: "", Error: nil}
	selectedFolderPath, err := zenity.SelectFile(zenity.Title(title), zenity.Directory())
	err = processZenityError(err)
	if err != nil {
		response.Error = err
	} else {
		if file.IsDir(selectedFolderPath) {
			response.Data = selectedFolderPath
		} else {
			response.Error = fmt.Errorf(`Accept directory only`)
		}
	}
	return response
}

func InfoDialog(title string, message string) error {
	return processZenityError(zenity.Info(message, zenity.Title(title)))
}

func WarnDialog(title string, message string) error {
	return processZenityError(zenity.Warning(message, zenity.Title(title)))
}

func ErrorDialog(title string, message string) error {
	return processZenityError(zenity.Error(message, zenity.Title(title)))
}

func SelectList(title string, message string, entries []string) models.Response[string] {
	response := models.Response[string]{Data: "", Error: nil}
	selectedEntry, err := zenity.List(message, entries, zenity.Title(title),
		zenity.DisallowEmpty(), // User must select a entry before to exit or can cancel
	)
	err = processZenityError(err)
	if err != nil {
		response.Error = err
	} else {
		response.Data = selectedEntry
	}
	return response
}

func MultiSelectList(title string, message string, entries []string) models.Response[[]string] {
	response := models.Response[[]string]{Data: []string{}, Error: nil}
	selectedEntries, err := zenity.ListMultiple(message, entries, zenity.Title(title), zenity.CheckList())
	err = processZenityError(err)
	if err != nil {
		response.Error = err
	} else {
		response.Data = selectedEntries
	}
	return response
}

func Input(title string, message string, defaultValue string) models.Response[string] {
	response := models.Response[string]{Data: defaultValue, Error: nil}
	selectedInput, err := zenity.Entry(message, zenity.Title(title), zenity.EntryText(defaultValue))
	err = processZenityError(err)
	if err != nil {
		response.Error = err
	} else {
		response.Data = selectedInput
	}
	return response
}
