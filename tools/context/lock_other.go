//go:build !linux && !darwin

package main

import "os"

// Unsupported hosts still have doctor, usage and collect.
func lockIndex(string) (*os.File, error) { return nil, errSearch }
