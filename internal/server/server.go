package server

import (
	"log"
	"net/http"
)

func Serve(port string) *http.Server{

	mux := http.NewServeMux()
	mux.HandleFunc("/progress/", ProgressHandler)
	mux.HandleFunc("/md-progress", MdProgressHandler)

	addr := ":" + port
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	log.Printf("Listening on %s", addr)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server.ListenAndServe: %v\n", err)
		}
	}()
	return server
}
