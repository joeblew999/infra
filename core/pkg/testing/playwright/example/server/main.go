package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

const defaultPort = "8888"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/about", aboutHandler)
	http.HandleFunc("/contact", contactHandler)
	http.HandleFunc("/submit", submitHandler)

	addr := ":" + port
	log.Printf("Example server running on http://localhost:%s\n", port)
	log.Printf("Routes: / /about /contact /submit\n")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := `<!DOCTYPE html>
<html>
<head>
    <title>Playwright Example - Home</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        nav { margin-bottom: 30px; }
        nav a { margin-right: 15px; color: #0066cc; text-decoration: none; }
        nav a:hover { text-decoration: underline; }
        h1 { color: #333; }
    </style>
</head>
<body>
    <nav>
        <a href="/">Home</a>
        <a href="/about">About</a>
        <a href="/contact">Contact</a>
    </nav>
    <h1 id="title">Welcome to Playwright Testing Example</h1>
    <p>This is a simple server to demonstrate Playwright automation.</p>
    <p>Navigate using the links above to test different pages.</p>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, tmpl)
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := `<!DOCTYPE html>
<html>
<head>
    <title>Playwright Example - About</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        nav { margin-bottom: 30px; }
        nav a { margin-right: 15px; color: #0066cc; text-decoration: none; }
        nav a:hover { text-decoration: underline; }
        h1 { color: #333; }
    </style>
</head>
<body>
    <nav>
        <a href="/">Home</a>
        <a href="/about">About</a>
        <a href="/contact">Contact</a>
    </nav>
    <h1 id="about-title">About This Example</h1>
    <p>This example demonstrates how to use the Playwright testing framework with Go.</p>
    <ul>
        <li>Automatic server lifecycle management</li>
        <li>HTTP readiness checking</li>
        <li>Browser automation with TypeScript tests</li>
        <li>Both CLI and go test integration</li>
    </ul>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, tmpl)
}

func contactHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := `<!DOCTYPE html>
<html>
<head>
    <title>Playwright Example - Contact</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        nav { margin-bottom: 30px; }
        nav a { margin-right: 15px; color: #0066cc; text-decoration: none; }
        nav a:hover { text-decoration: underline; }
        h1 { color: #333; }
        form { margin-top: 20px; }
        label { display: block; margin-top: 10px; }
        input, textarea { width: 100%; padding: 8px; margin-top: 5px; }
        button { margin-top: 15px; padding: 10px 20px; background: #0066cc; color: white; border: none; cursor: pointer; }
        button:hover { background: #0052a3; }
    </style>
</head>
<body>
    <nav>
        <a href="/">Home</a>
        <a href="/about">About</a>
        <a href="/contact">Contact</a>
    </nav>
    <h1>Contact Form</h1>
    <form id="contact-form" action="/submit" method="POST">
        <label for="name">Name:</label>
        <input type="text" id="name" name="name" required>

        <label for="email">Email:</label>
        <input type="email" id="email" name="email" required>

        <label for="message">Message:</label>
        <textarea id="message" name="message" rows="5" required></textarea>

        <button type="submit" id="submit-btn">Send Message</button>
    </form>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, tmpl)
}

func submitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/contact", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	email := r.FormValue("email")
	message := r.FormValue("message")

	tmpl := template.Must(template.New("success").Parse(`<!DOCTYPE html>
<html>
<head>
    <title>Playwright Example - Success</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        nav { margin-bottom: 30px; }
        nav a { margin-right: 15px; color: #0066cc; text-decoration: none; }
        nav a:hover { text-decoration: underline; }
        .success { background: #d4edda; border: 1px solid #c3e6cb; color: #155724; padding: 15px; border-radius: 4px; }
        .data { margin-top: 20px; background: #f8f9fa; padding: 15px; border-radius: 4px; }
    </style>
</head>
<body>
    <nav>
        <a href="/">Home</a>
        <a href="/about">About</a>
        <a href="/contact">Contact</a>
    </nav>
    <div class="success" id="success-message">
        <strong>Success!</strong> Your message has been received.
    </div>
    <div class="data">
        <h3>Submitted Data:</h3>
        <p><strong>Name:</strong> <span id="submitted-name">{{.Name}}</span></p>
        <p><strong>Email:</strong> <span id="submitted-email">{{.Email}}</span></p>
        <p><strong>Message:</strong> <span id="submitted-message">{{.Message}}</span></p>
    </div>
</body>
</html>`))

	data := struct {
		Name    string
		Email   string
		Message string
	}{
		Name:    name,
		Email:   email,
		Message: message,
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, data)
}
