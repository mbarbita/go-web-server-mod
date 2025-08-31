package gowebservermod

import (
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

type ServerCfg struct {
	IPAddr        string
	IPAddrPort    string
	HTTPEnabled   bool
	IPAddrTLS     string
	IPAddrTLSPort string
	TLSEnabled    bool
	CRTFile       string
	KeyFile       string
	TemplatePath  string
	TemplateFile  string
}

var (
	// Paths are relative to function that calls package functions
	DefaultServerCfg = &ServerCfg{
		IPAddr:        "localhost",
		IPAddrPort:    "80",
		HTTPEnabled:   false,
		IPAddrTLS:     "localhost",
		IPAddrTLSPort: "443",
		TLSEnabled:    false,
		CRTFile:       "pki/server.crt",
		KeyFile:       "pki/server.key",
		TemplatePath:  "templates/*.*",
		TemplateFile:  "server-index.html",
	}
	HtmlTemplate     = template.Must(template.ParseGlob(DefaultServerCfg.TemplatePath))
	TemplateData any = nil
)

func InitAndRun() {
	var wg sync.WaitGroup

	// Handlers
	// Handles only /
	http.HandleFunc("/{$}", index)
	http.HandleFunc("/home.html", home)

	//TLS server
	if DefaultServerCfg.TLSEnabled {
		wg.Go(func() {
			addr := strings.Join([]string{DefaultServerCfg.IPAddrTLS, ":", DefaultServerCfg.IPAddrTLSPort}, "")
			log.Printf("TLS Server: https://%s\n", addr)
			err := http.ListenAndServeTLS(
				addr, DefaultServerCfg.CRTFile, DefaultServerCfg.KeyFile, nil)
			if err != nil {
				// panic("ListenAndServeTLS: " + err.Error())
				log.Println("ListenAndServeTLS:", err)
			}
			log.Println("TLS server terminated.")
		})
	} else {
		log.Println("TLS server disabled.")
	}

	// http server
	if DefaultServerCfg.HTTPEnabled {
		wg.Go(func() {
			addr := strings.Join([]string{DefaultServerCfg.IPAddr, ":", DefaultServerCfg.IPAddrPort}, "")
			log.Printf("Server: http://%s\n", addr)
			err := http.ListenAndServe(addr, nil)
			if err != nil {
				log.Println("ListenAndServe:", err)

			}
			log.Println("HTTP server terminated or none started.")
		})
	} else {
		log.Println("HTTP server disabled.")
	}
	wg.Wait()
	log.Println("Servers terminated or not started.")
}

func home(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/index.html", http.StatusSeeOther)
}

func index(w http.ResponseWriter, r *http.Request) {
	err := HtmlTemplate.ExecuteTemplate(w, DefaultServerCfg.TemplateFile, TemplateData)
	if err != nil {
		log.Println("execute template error:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError)+"\n\nTry later.",
			http.StatusInternalServerError)
		// Reloading templates online after fixing them resume the server functionality.
		// todo: maybe a vulnerability, will see
		HtmlTemplate = template.Must(template.ParseGlob(DefaultServerCfg.TemplatePath))
		return
	}
}

func CheckServerTLSFiles() bool {
	if _, err := os.Stat(DefaultServerCfg.KeyFile); errors.Is(err, os.ErrNotExist) {
		log.Println("No TLS Key file")
		return false
	}
	if _, err := os.Stat(DefaultServerCfg.CRTFile); errors.Is(err, os.ErrNotExist) {
		log.Println("No TLS CRT file")
		return false
	}
	return true
}
