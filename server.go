package server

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
	IP           string
	Port         string
	HTTPEnabled  bool
	IPTLS        string
	PortTLS      string
	TLSEnabled   bool
	CRTFile      string
	KeyFile      string
	TemplatePath string
	TemplateFile string
}

var (
	// Paths are relative to function that calls package functions
	DefaultServerCfg = &ServerCfg{
		IP:           "localhost",
		Port:         "80",
		HTTPEnabled:  false,
		IPTLS:        "localhost",
		PortTLS:      "443",
		TLSEnabled:   false,
		CRTFile:      "pki/server.crt",
		KeyFile:      "pki/server.key",
		TemplatePath: "templates/*.*",
		TemplateFile: "server-index.html",
	}
	HtmlTemplate     = template.Must(template.ParseGlob(DefaultServerCfg.TemplatePath))
	TemplateData any = nil
)

func InitAndRun() {
	var wg sync.WaitGroup

	// Handlers
	http.HandleFunc("/{$}", serverIndex) // Handles only /

	//TLS server
	if DefaultServerCfg.TLSEnabled {
		wg.Go(func() {
			addr := strings.Join([]string{DefaultServerCfg.IPTLS, ":", DefaultServerCfg.PortTLS}, "")
			if DefaultServerCfg.IPTLS == "" {
				addr = strings.Join([]string{":", DefaultServerCfg.PortTLS}, "")
				log.Println("server: TLS server listening on ANY machine IP!")
				log.Printf("server: TLS server: https://localhost:%s\n", DefaultServerCfg.PortTLS)
			} else {
				log.Printf("server: TLS server: https://%s\n", addr)
			}
			err := http.ListenAndServeTLS(
				addr, DefaultServerCfg.CRTFile, DefaultServerCfg.KeyFile, nil)
			if err != nil {
				log.Println("server: ListenAndServeTLS:", err)
			}
			log.Println("server: TLS server terminated.")
		})
	} else {
		log.Println("server: TLS server disabled.")
	}

	// http server
	if DefaultServerCfg.HTTPEnabled {
		wg.Go(func() {
			addr := strings.Join([]string{DefaultServerCfg.IP, ":", DefaultServerCfg.Port}, "")
			if DefaultServerCfg.IP == "" {
				addr = strings.Join([]string{":", DefaultServerCfg.Port}, "")
				log.Println("server: server listening on ANY machine IP!\n")
				log.Printf("server: http://localhost:%s\n", DefaultServerCfg.Port)
			} else {
				log.Printf("server: http server: http://%s\n", addr)
			}
			err := http.ListenAndServe(addr, nil)
			if err != nil {
				log.Println("server: ListenAndServe:", err)

			}
			log.Println("server: HTTP server terminated or none started.")
		})
	} else {
		log.Println("server: HTTP server disabled.")
	}
	wg.Wait()
	log.Println("server: servers terminated or not started.")
}

func serverIndex(w http.ResponseWriter, r *http.Request) {
	err := HtmlTemplate.ExecuteTemplate(w, DefaultServerCfg.TemplateFile, TemplateData)
	if err != nil {
		log.Println("server: execute template error:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError)+"\n\nTry later.",
			http.StatusInternalServerError)
		return
	}
}

func CheckServerTLSFiles() bool {
	if _, err := os.Stat(DefaultServerCfg.KeyFile); errors.Is(err, os.ErrNotExist) {
		log.Println("server: No TLS Key file")
		return false
	}
	if _, err := os.Stat(DefaultServerCfg.CRTFile); errors.Is(err, os.ErrNotExist) {
		log.Println("server: No TLS CRT file")
		return false
	}
	return true
}
