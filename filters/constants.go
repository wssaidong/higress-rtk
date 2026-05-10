package filters

type FilterFunc func(string) string

const (
	RawCap                  = 10 * 1024 * 1024
	MinCompressSize         = 500
	DetectWindow            = 1024
	GitDiffHunkMaxLines     = 100
	GrepPerFileMax          = 10
	FindPerDirMax           = 10
	FindTotalDirMax         = 20
	StatusMaxFiles          = 10
	StatusMaxUntracked      = 10
	LsExtSummaryTop         = 5
	TreeMaxLines            = 200
	DedupLineMax            = 2000
	SmartTruncateHead       = 120
	SmartTruncateTail       = 60
	SmartTruncateMinLines   = 250
	ReadNumberedMinHitRatio = 0.7
	SearchListPerDirMax     = 10
	SearchListTotalDirMax   = 20
	GitDiffMaxLines         = 500
)

var LsNoiseDirs = []string{
	"node_modules", ".git", "target", "__pycache__",
	".next", "dist", "build", ".venv", "venv",
	".cache", ".idea", ".vscode", ".DS_Store",
}
