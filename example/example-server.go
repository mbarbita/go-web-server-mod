package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"text/template"

	cfgutils "github.com/mbarbita/go-cfgutils"
	server "github.com/mbarbita/go-web-server-mod"
)

type FileElem struct {
	Name string
	Dir  string
}

var (
	htmlTemplate  *template.Template
	dirListGlobal = make([]FileElem, 0)
	fileCfg       = cfgutils.ReadCfgFile("ini.txt", true)
)

func main() {

	// Enable TLS server
	// server.DefaultServerCfg.TLSEnabled = server.CheckServerTLSFiles()

	// Disable TLS server
	server.DefaultServerCfg.TLSEnabled = false

	// Enable http server
	server.DefaultServerCfg.HTTPEnabled = true

	server.DefaultServerCfg.IP = fileCfg["IP"]
	// server.DefaultServerCfg.IPTLS = server.DefaultServerCfg.IP

	// server.DefaultServerCfg.TemplateFile = fileCfg["index"]
	
	htmlTemplate = template.Must(template.ParseGlob("templates/*.*"))
	readDlDirStruct()
	

	// http.HandleFunc("/", index)

	// Add handler for /example
	http.HandleFunc("/example", example)
	// s := fmt.Sprint("example page at: http://", server.DefaultServerCfg.IP, ":", server.DefaultServerCfg.Port,
	// "/example")
	// s := fmt.Sprint("example page at: http://localhost/example")
	// fmt.Println(s)
	fmt.Println("example page at: http://localhost/example")

	http.HandleFunc("/download.html/", download)
	fmt.Println("download page at: http://localhost/download.html")
	fmt.Println("file server at: http://localhost/download")

	http.Handle("/download/", http.StripPrefix("/download/", http.FileServer(http.Dir("download"))))
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "img/favicon.ico")
	})

	// Run:
	server.InitAndRun()
}

// func index(w http.ResponseWriter, r *http.Request) {
// 	http.Redirect(w, r, "/download.html", http.StatusSeeOther)
// }

// add func for /example
func example(w http.ResponseWriter, r *http.Request) {
	tplData := "example template data 123"
	server.HtmlTemplate.ExecuteTemplate(w, "example.html", tplData)
}

func download(w http.ResponseWriter, r *http.Request) {
	// TODO rework
	// Define a struct for sending data to templates
	type TData struct {
		FList   []FileElem
		DirList *[]FileElem
		ReqURL  string
		NoFiles string
		Host    string
		User    string
	}

	htmlTemplate = template.Must(template.ParseGlob("templates/*.*"))
	readDlDirStruct()

	// init struct
	tData := new(TData)
	tData.DirList = &dirListGlobal
	tData.Host = r.Host

	//Read files
	reqURL := r.URL.Path[len("/download.html/"):]
	// fmt.Println("reqURL:", reqURL) //dbg
	folderPath := "download"
	folderURL := "/" + folderPath

	if reqURL != "" {
		folderPath += "/" + reqURL
		folderURL += "/" + reqURL
		tData.ReqURL = reqURL
	} else {
		tData.ReqURL = folderPath
	}

	path, _ := filepath.Abs(folderPath)
	// fmt.Println("path for abs:", path) //dbg

	// Read folder structure
	files, err := os.ReadDir(folderPath)
	if err != nil {
		log.Println("download read dir error:", err)
		// http.Error(w, http.StatusText(http.StatusInternalServerError),
		// http.Redirect(w, r, "/downloads.html", http.StatusNotFound))
		return
	}

	// Add files to slice of [name, folderURL]
	var felem FileElem
	var i int
	for _, file := range files {
		fi, _ := os.Lstat(filepath.Join(path, file.Name()))
		// if err != nil {
		// 	log.Fatal(err)
		// }

		switch mode := fi.Mode(); {
		case mode.IsRegular():
			felem.Name = file.Name()
			felem.Dir = folderURL
			tData.FList = append(tData.FList, felem)
			i++
			// fmt.Println(file, "regular file") //dbg
		case mode.IsDir():

			// fmt.Println(file, "directory") //dbg
		case mode&fs.ModeSymlink != 0:

			// fmt.Println(file, "symbolic link") //dbg
		case mode&fs.ModeNamedPipe != 0:
			// fmt.Println(file, "named pipe") //dbg
		}

		// Files
		// if !file.IsDir() {
		// 	felem.Name = file.Name()
		// 	felem.Dir = folderURL
		// 	tData.FList = append(tData.FList, felem)
		// 	i++
		// }
	}
	if i > 0 {
		tData.NoFiles = "false"
	}

	// Process template and write to response to client
	// fmt.Println(tData)
	err = htmlTemplate.ExecuteTemplate(w, "02-download.html", tData)
	if err != nil {
		log.Println("download execute template error:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError)
		return
	}

}

func readDlDirStruct() {
	// Read folder structure for global variable dirListGlobal
	dirListGlobal = nil
	files, err := os.ReadDir("download")
	if err != nil {
		log.Println("download read dir error:", err)
		return
	}
	// files, _ = os.ReadDir(dir)
	path, _ := filepath.Abs("download")
	// 	for _, file := range files {
	//     fmt.Println(filepath.Join(path, file.Name()))
	// }

	// Add files and folders to separate slices of [name, folderURL]
	var direlem FileElem
	for _, file := range files {
		// Folders
		// if file.IsDir() {
		// 	direlem.Name = file.Name()
		// 	direlem.Dir = "download/" + file.Name()
		// 	dirListGlobal = append(dirListGlobal, direlem)
		// }
		fi, err := os.Lstat(filepath.Join(path, file.Name()))
		if err != nil {
			log.Fatal(err)
		}
		// fmt.Printf("permissions: %#o\n", fi.Mode().Perm()) // 0o400, 0o777, etc.
		switch mode := fi.Mode(); {
		case mode.IsRegular():
			// fmt.Println("regular file") //dbg
		case mode.IsDir():
			direlem.Name = file.Name()
			direlem.Dir = "download/" + file.Name()
			dirListGlobal = append(dirListGlobal, direlem)
			// fmt.Println(direlem, "directory") //dbg
		case mode&fs.ModeSymlink != 0:
			direlem.Name = file.Name()
			direlem.Dir = "download/" + file.Name()
			dirListGlobal = append(dirListGlobal, direlem)
			// fmt.Println(direlem, "symbolic link") //dbg
		case mode&fs.ModeNamedPipe != 0:
			// fmt.Println("named pipe") //dbg
		}
	}
}
