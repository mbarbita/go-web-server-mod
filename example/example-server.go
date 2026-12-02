package main

import (
	"fmt"
	"net/http"

	server "github.com/mbarbita/go-web-server-mod"
)

func main() {

	// Enable TLS server
	// server.DefaultServerCfg.TLSEnabled = server.CheckServerTLSFiles()

	// Disable TLS server
	server.DefaultServerCfg.TLSEnabled = false

	// Enable http server
	server.DefaultServerCfg.HTTPEnabled = true

	server.DefaultServerCfg.IP = ""
	// server.DefaultServerCfg.IPTLS = server.DefaultServerCfg.IP

	// Add handler for /example
	http.HandleFunc("/example", example)
	// s := fmt.Sprint("example page at: http://", server.DefaultServerCfg.IP, ":", server.DefaultServerCfg.Port,
	// "/example")
	// s := fmt.Sprint("example page at: http://localhost/example")
	// fmt.Println(s)
	fmt.Println("example page at: http://localhost/example")

	http.Handle("/download/", http.StripPrefix("/download/", http.FileServer(http.Dir("download"))))

	// Run:
	server.InitAndRun()
}

// add func for /example
func example(w http.ResponseWriter, r *http.Request) {
	tplData := "example template data 123"
	server.HtmlTemplate.ExecuteTemplate(w, "example.html", tplData)
}
