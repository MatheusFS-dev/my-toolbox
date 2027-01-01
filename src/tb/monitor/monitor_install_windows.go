//go:build windows

package monitor

import (
	"fmt"
	"github.com/MatheusFS-dev/my-toolbox/src/cli/installer"
)

func Install(installation installer.Context) error {
	return fmt.Errorf("Monitor supports Linux and WSL only")
}

func Uninstall(installation installer.Context) error {
	return fmt.Errorf("Monitor supports Linux and WSL only")
}

func Installed() (bool, error) {
	return false, nil
}

func UpdateNeeded(string) (bool, error) {
	return false, nil
}
