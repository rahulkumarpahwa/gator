package extra

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// This is not the part of the project and just to make the test case run for the .gatorconfig.json
func CopyToRoot(flePath string) {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		return
	}

	finalPath := filepath.Join(dir, flePath)
	fmt.Println(finalPath)

	// Note : "~/ does not work with exec.Command() as it does not invoke shell to execute command"
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println(err)
		return
	}

	cmd := exec.Command("cp", finalPath, home)
	err = cmd.Run()
	if err != nil {
		fmt.Println(err)
		return
	}
}
