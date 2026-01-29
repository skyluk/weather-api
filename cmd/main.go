package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/julienschmidt/httprouter"

	"github.com/skyluk/forecast-api/internal/appcontext"
	"github.com/skyluk/forecast-api/internal/server"
)

func main() {
	appCtx := appcontext.GetAppContext()

	srv, err := server.NewApiServer(appCtx.GetWeatherAdapter())
	if err != nil {
		log.Fatalf("Erorr initializing api server: %v", err)
	}

	router := httprouter.New()

	// ex. curl -X GET http://localhost:8080/api/v1/forecast/40.18443,-105.1467
	router.GET("/api/v1/forecast/:coordinate", srv.HandleForecastRequest)

	fmt.Println("Starting weather forecast API on port 8080")

	// NOTE if this was a production system, this would be initialized
	// using http.ListenAndServeTLS() or proxied via a webserver.
	if err := http.ListenAndServe(":8080", router); err != nil {
		appCtx.GetLogger().Fatalf("Error starting http server: %v", err)
	}
}
