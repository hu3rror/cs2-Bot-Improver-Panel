//go:build !windows

package core

import "errors"

func findSteamExecutable(string) string { return "" }

func startWindowsSteam(string, []string) error { return errors.New("unsupported") }

func isElevationRequired(error) bool { return false }

func elevateWindowsSteam(string, []string) error { return errors.New("unsupported") }
