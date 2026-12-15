//go:build !linux

package main

func measureAccessStorage(string, string) (int64, error) { return 0, nil }
