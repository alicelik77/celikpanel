//go:build !linux

package main

func removeSiteStagingFolders(int) error { return nil }
