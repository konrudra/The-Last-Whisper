package main

import (
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed game.html
var gameHTML []byte

func main() {
	dir := filepath.Join(os.TempDir(), "TheLastWhisper")
	os.MkdirAll(dir, 0755)
	path := filepath.Join(dir, "The-Last-Whisper.html")
	os.WriteFile(path, gameHTML, 0644)
	exec.Command("rundll32", "url.dll,FileProtocolHandler", path).Start()
}
