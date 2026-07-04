# ASCII Art Web

A web application that converts user-submitted text into ASCII art banners, rendered in the browser through a local Go server.

## 📖 Description

The ASCII Art Web project accepts text input and displays it in the selected font style, running locally through a browser. Built with Go's standard `net/http` library, the server processes form submissions, validates input, and renders the ASCII banner output back to the client.

## 🎯 Key Features

- Text-to-ASCII-art conversion with three banner styles: Standard, Shadow, Thinkertoy
- Server-side input validation (empty input, ASCII character range checks)
- Simple, responsive web interface for real-time interaction

## 🛠️ Technologies

- Go (standard library, `net/http`, `html/template`)
- HTML/CSS

## 🚀 Usage

```bash
git clone https://github.com/adilzhan-dev/ascii-art-web.git
cd ascii-art-web
go run main.go
```

Then open your browser and go to: `http://localhost:8080/`

1. Enter text in the input field
2. Select the desired banner (Standard, Shadow, Thinkertoy)
3. Click the "Send" button to display the result

## ⚙️ Implementation Details: Algorithm

1. The user enters text and selects a banner format (Standard, Shadow, Thinkertoy)
2. The data is sent to the server via a POST request to `/ascii-art`
3. The server checks that the input is not empty
4. The server checks that the data matches the ASCII format
5. The server reads the selected banner file and processes the text
6. The result is displayed as ASCII art in the browser

## 📂 Project Structure

```
ascii-art-web/
├── main.go
├── templates/
├── banners/
└── go.mod
```

## ⚠️ Known Limitations

Educational project built as part of the Tomorrow School (Astana Hub) curriculum — designed to practice HTTP servers, form handling, and file-based text processing in Go, rather than for production use.

## 👤 Authors

- Adilzhan Kusherbay ([@adilzhan-dev](https://github.com/adilzhan-dev))

## 📄 License

MIT
