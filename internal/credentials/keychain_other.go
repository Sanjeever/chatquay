//go:build !darwin && !windows

package credentials

import "errors"

func Open() (Store, error) { return nil, errors.New("system credentials require macOS or Windows") }
