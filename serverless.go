package serverless

import (
	"net/http"
	"os"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
	"github.com/ad2ien/md-tasks-progress-badge/internal/progressbadge"
)

const (
	gcloudFuncSourceDir = "serverless_function_source_code"
)

func Progress(w http.ResponseWriter, r *http.Request) {
	progressbadge.ProgressHandler(w, r)
}

func init() {
	fixDir()
	functions.HTTP("Progress", Progress)
}

func fixDir() {
	fileInfo, err := os.Stat(gcloudFuncSourceDir)
	if err == nil && fileInfo.IsDir() {
		_ = os.Chdir(gcloudFuncSourceDir)
	}
}
