# ASCII Art Web

## Description

ASCII Art Web is a web version of the ASCII Art project.

It allows users to enter text, choose a banner style (standard, shadow, or thinkertoy), and generate ASCII art directly from a web browser.

## Authors

- Your Name

## Usage: how to run

1. Make sure the banner files exist:

- standard.txt
- shadow.txt
- thinkertoy.txt

2. Run the server:

```bash
go run .
```

3. Open a browser:

```text
http://localhost:8080
```

## Implementation details: algorithm

1. Start an HTTP server.
2. Serve the main HTML page on GET `/`.
3. Receive form data through POST `/ascii-art`.
4. Read the selected banner file.
5. Convert the input text into ASCII art using the banner representation.
6. Render the result inside the HTML template using Go templates.
7. Return appropriate HTTP status codes:
   - 200 OK
   - 400 Bad Request
   - 404 Not Found
   - 500 Internal Server Error