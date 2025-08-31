package main

import (
	"fmt"
	"net/http"

	server "github.com/mbarbita/go-web-server-mod"
)

func main() {

	// Enable TLS server
	server.DefaultServerCfg.TLSEnabled = server.CheckServerTLSFiles()

	// Enable http server
	server.DefaultServerCfg.HTTPEnabled = true

	// Add handler for /example
	http.HandleFunc("/example", example)
	s := fmt.Sprint("example page at: http://", server.DefaultServerCfg.IPAddr, ":", server.DefaultServerCfg.IPAddrPort,
		"/example")
	fmt.Println(s)

	// Run:
	server.InitAndRun()
}

// add func for /test
func example(w http.ResponseWriter, r *http.Request) {
	tplData := "example template data"
	server.HtmlTemplate.ExecuteTemplate(w, "example.html", tplData)
}
