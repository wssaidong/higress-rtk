package main

type RTKConfig struct {
	Enabled         bool
	MinCompressSize int
	RawCap          int
	Caveman         CavemanConfig
}

type CavemanConfig struct {
	Enabled bool
	Level   string
}

func DefaultConfig() RTKConfig {
	return RTKConfig{
		Enabled:         true,
		MinCompressSize: 500,
		RawCap:          10 * 1024 * 1024,
		Caveman: CavemanConfig{
			Enabled: false,
			Level:   "lite",
		},
	}
}
