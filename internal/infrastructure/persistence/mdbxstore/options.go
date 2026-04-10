package mdbxstore

import (
	"os"
	"time"
)

type Options struct {
	Path            string
	Mode            os.FileMode
	MaxDatabases    uint64
	MaxReaders      uint64
	SyncPeriod      time.Duration
	SyncBytes       uint
	MapSizeLower    int
	MapSizeNow      int
	MapSizeUpper    int
	GrowthStep      int
	ShrinkThreshold int
	PageSize        int
	EnvFlags        uint
}

func DefaultOptions(path string) Options {
	return Options{
		Path:            path,
		Mode:            0o600,
		MaxDatabases:    8,
		MaxReaders:      64,
		SyncPeriod:      time.Second,
		SyncBytes:       1 << 20,
		MapSizeLower:    32 << 20,
		MapSizeNow:      32 << 20,
		MapSizeUpper:    1 << 30,
		GrowthStep:      16 << 20,
		ShrinkThreshold: 16 << 20,
		PageSize:        4096,
		EnvFlags:        0,
	}
}
