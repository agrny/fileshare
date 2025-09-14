package main

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
)

//go:embed static/*
var static embed.FS

const uploadDir = "./shared"

type FileInfo struct {
	Name string
	Size string
	Time string
}

func main() {
	os.MkdirAll(uploadDir, 0755)

	// serve embedded JS/CSS
	http.Handle("/static/", http.FileServer(http.FS(static)))

	// main page
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			r.ParseMultipartForm(32 << 20)
			files := r.MultipartForm.File["files"]
			for _, fheader := range files {
				src, _ := fheader.Open()
				defer src.Close()
				dst, _ := os.Create(filepath.Join(uploadDir, filepath.Base(fheader.Filename)))
				io.Copy(dst, src)
				dst.Close()
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		entries, _ := os.ReadDir(uploadDir)
		var files []FileInfo
		for _, e := range entries {
			if info, err := e.Info(); err == nil && !info.IsDir() {
				files = append(files, FileInfo{
					Name: info.Name(),
					Size: fmt.Sprintf("%.2f MB", float64(info.Size())/1024/1024),
					Time: info.ModTime().Format("2006-01-02 15:04"),
				})
			}
		}
		tpl.Execute(w, files)
	})

	http.Handle("/files/",
		http.StripPrefix("/files/", http.FileServer(http.Dir(uploadDir))))

	ip := getLANIP()
	fmt.Printf("📂 Visit: http://%s:8080\n", ip)
	http.ListenAndServe(":8080", nil)
}

var tpl = template.Must(template.New("index").Parse(`
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Go FileShare</title>
<link rel="stylesheet" href="/static/style.css">
</head>
<body>
<h1>📂 Go FileShare</h1>
<input type="file" id="files" multiple><br><br>
<button onclick="upload()">Upload</button>
<div id="progress"></div>
<h2>Files</h2>
<table>
<tr><th>Name</th><th>Size</th><th>Modified</th><th>Download</th></tr>
{{range .}}
<tr>
  <td>{{.Name}}</td>
  <td>{{.Size}}</td>
  <td>{{.Time}}</td>
  <td><a href="/files/{{.Name}}">⬇️</a></td>
</tr>
{{end}}
</table>
<script src="/static/app.js"></script>
</body>
</html>
`))

func getLANIP() string {
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			return ipnet.IP.String()
		}
	}
	return "localhost"
}
