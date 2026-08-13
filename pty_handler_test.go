package main

import "testing"

func TestRunInteractive_BinaryNotFound(t *testing.T) {
	if err := RunInteractive("this-binary-does-not-exist-xyz", nil); err == nil {
		t.Error("RunInteractive with missing binary expected error, got nil")
	}
}
