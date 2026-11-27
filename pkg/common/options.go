package common

func WithAppId(id string) {
	appId = id
}

func GetAppId() string {
	if len(appId) == 0 {
		appId = "GoApp"
	}
	return appId
}

func GetLinuxDesktopFileFieldCodes() []string {
	return []string{
		"%f", "%F", "%u", "%U",
		"%i", "%c", "%k", "%d", "%D",
		"%n", "%N", "%v", "%m",
	}
}
