package serverless

import (
	"net/http"
	"os"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
	"github.com/ad2ien/md-tasks-progress-badge/internal/server"
)

const (
	gcloudFuncSourceDir = "serverless_function_source_code"
)

// Entry point for GCP serverless function
func Progress(w http.ResponseWriter, r *http.Request) {
	mux := http.NewServeMux()
	mux.HandleFunc("/value/", server.ProgressHandler)
	mux.HandleFunc("/md", server.MdProgressHandler)
	mux.ServeHTTP(w, r)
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
