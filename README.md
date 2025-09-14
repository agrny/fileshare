# Go FileShare (Fixed)

A simple but feature-rich file sharing server written in Go.  
Run it on your PC, and access from your phone or any device on your LAN.

## 📂 Features
- Upload and download files via browser
- Multiple file upload with progress bars
- File listing with name, size, last modified, and download button
- Auto-detects LAN IP and prints URL at startup
- Resumable downloads (HTTP range requests)
- Embedded static assets (`app.js`, `style.css`)

## 🚀 Usage

1. Unzip this folder.
2. Make sure Go 1.16+ is installed.
3. Run:
   ```bash
   go run fileshare.go
   ```
4. On startup you’ll see something like:
   ```
   📂 Visit: http://192.168.1.42:8080
   ```
   Open that in your phone/PC browser.

## 📁 Project Structure

```
fileshare/
 ├─ fileshare.go      # Main Go server
 └─ static/
     ├─ app.js        # Upload logic + progress bars
     └─ style.css     # Styles for the UI
```

## 🔒 Notes
- Uploaded files go into `./shared` (created automatically).
- Works on LAN only by default. Don’t expose to the internet without HTTPS + auth.
