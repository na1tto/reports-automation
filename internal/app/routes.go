package app

import "net/http"

func (app *App) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", app.HomeHandler)
	mux.HandleFunc("/reports", app.CreateReportHandler)
	mux.Handle("/downloads/", http.StripPrefix("/downloads/", http.FileServer(http.Dir(app.config.ReportOutputDir))))

	return mux
}
