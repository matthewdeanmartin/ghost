package main

import "golang.org/x/sys/windows"

func picturesFolder() (string, error) { return windows.KnownFolderPath(windows.FOLDERID_Pictures, 0) }
