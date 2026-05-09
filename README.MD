# ASCII art web



## Description

The "Ascii Art Web" project accepts text and displays it in the selected font type, running locally through a browser.



## Authors

- Adilzhan Kusherbay (#akusherb)



## Usage

1. Launch the server via terminal: `go run main.go`
2. Open your browser and go to: `http://localhost:8080/`
3. Enter text in the input field
4. Select the desired banner (Standard, Shadow, Thinkertoy)
5. Click the "Send" button to display the result



## Implementation Details: Algorithm

1. The user enters text and selects a banner format (Standard, Shadow, Thinkertoy).
2. The data is sent to the server via POST request to `/ascii-art`.
3. The server checks that the input is not empty.
4. The server checks that the data matches the ASCII format.
5. The server reads the selected banner file and processes the text.
6. The result is displayed as ASCII art in the browser.