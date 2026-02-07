//go:build !linux

package capabilities

import "fmt"

func checkCapabilities() (*Status, error) {
	return nil, fmt.Errorf("capability checking is only supported on Linux")
}
