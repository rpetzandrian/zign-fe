// --- HOW TO RUN ---
// Standard run:
//    go run main.go
//
// Troubleshooting (macOS "missing LC_UUID" error):
//    CGO_ENABLED=0 go run main.go

package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// --- Configuration ---
const (
	AppPort = ":3001"
)

// --- Data Structures ---

type SignData struct {
	IsValid          bool        `json:"is_valid"`
	SignAt           interface{} `json:"sign_at"`
	Provider         string      `json:"provider"`
	Author           string      `json:"author"`
	Checksum         string      `json:"checksum"`
	DocumentCoverURL string      `json:"document_cover_url"` // Added field
}

type APIResponse struct {
	Success bool     `json:"success"`
	Message string   `json:"message"`
	Data    SignData `json:"data"`
}

type PageData struct {
	Submitted bool
	Error     string
	ID        string
	Result    *APIResponse
}

// --- HTML Template ---
const htmlTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>PDF Sign Validator</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.0.0/css/all.min.css" />
    <style>
        .theme-bg { background-color: #E85B81; }
        .theme-text { color: #E85B81; }
        .theme-border { border-color: #E85B81; }
        .theme-ring:focus { --tw-ring-color: #E85B81; }
    </style>
</head>
<body class="bg-gray-100 min-h-screen flex flex-col items-center justify-center p-4 font-sans">

    <div class="w-full max-w-2xl bg-white rounded-xl shadow-lg overflow-hidden">
        
        <!-- Header -->
        <div class="theme-bg p-6 text-center">
            <h1 class="text-2xl font-bold text-white">
                <i class="fa-solid fa-file-signature mr-2"></i> Document Validator
            </h1>
            <p class="text-white opacity-90 mt-1">Verify digital signatures securely</p>
        </div>

        <!-- Error Message -->
        {{if .Error}}
        <div class="p-4 mx-6 mt-6 bg-red-50 border-l-4 border-red-500 text-red-700 rounded-r shadow-sm">
            <div class="flex items-center">
                <i class="fa-solid fa-circle-exclamation mr-2"></i>
                <p>{{.Error}}</p>
            </div>
        </div>
        {{end}}

        <!-- Welcome / No ID State -->
        {{if not .Submitted}}
        <div class="p-10 text-center text-gray-500">
            <div class="inline-block p-4 rounded-full bg-gray-100 mb-4">
                <i class="fa-solid fa-qrcode text-4xl text-gray-400"></i>
            </div>
            <h3 class="text-lg font-semibold text-gray-700">Ready to Verify</h3>
            <p class="mt-2 text-sm">Please scan a QR code or access a validation link containing a document key.</p>
        </div>
        {{end}}

        <!-- Results Section -->
        {{if and .Submitted (not .Error)}}
        <div class="p-6 bg-gray-50 animate-fade-in">
            {{if .Result.Success}}
                <!-- Status Badge -->
                <div class="flex justify-center mb-8">
                    {{if .Result.Data.IsValid}}
                        <div class="flex items-center bg-green-100 text-green-800 px-6 py-3 rounded-full border border-green-200 shadow-sm">
                            <i class="fa-solid fa-circle-check text-2xl mr-3"></i>
                            <div>
                                <span class="block font-bold text-lg">Signature Valid</span>
                                <span class="text-xs uppercase tracking-wider">Document Authenticated</span>
                            </div>
                        </div>
                    {{else}}
                        <div class="flex items-center bg-red-100 text-red-800 px-6 py-3 rounded-full border border-red-200 shadow-sm">
                            <i class="fa-solid fa-circle-xmark text-2xl mr-3"></i>
                            <div>
                                <span class="block font-bold text-lg">Signature Invalid</span>
                                <span class="text-xs uppercase tracking-wider">Verification Failed</span>
                            </div>
                        </div>
                    {{end}}
                </div>

                <!-- Document Cover Image (If Available) -->
                {{if .Result.Data.DocumentCoverURL}}
                <div class="mb-6 flex justify-center">
                    <div class="relative group">
						<img src="{{.Result.Data.DocumentCoverURL}}" alt="Document Cover" 
							class="h-48 w-auto object-contain rounded-lg border border-gray-200 shadow-md bg-white">
						<div class="absolute bottom-2 right-2 bg-black bg-opacity-60 text-white text-xs px-2 py-1 rounded">
						Preview
						</div>
                    </div>
                </div>
                {{end}}

                <!-- Details Grid -->
                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div class="bg-white p-4 rounded-lg border border-gray-200 shadow-sm">
                        <p class="text-xs text-gray-500 uppercase font-semibold mb-1">Signed By</p>
                        <p class="text-gray-800 font-medium break-words">{{.Result.Data.Author}}</p>
                    </div>
                    <div class="bg-white p-4 rounded-lg border border-gray-200 shadow-sm">
                        <p class="text-xs text-gray-500 uppercase font-semibold mb-1">Sign Provider</p>
                        <p class="text-gray-800 font-medium">{{.Result.Data.Provider}}</p>
                    </div>
                    <div class="bg-white p-4 rounded-lg border border-gray-200 shadow-sm">
                        <p class="text-xs text-gray-500 uppercase font-semibold mb-1">Signed At</p>
                        <p class="text-gray-800 font-medium">{{.Result.Data.SignAt}}</p>
                    </div>
                    <div class="bg-white p-4 rounded-lg border border-gray-200 shadow-sm cursor-pointer hover:bg-blue-50 transition-colors group relative" 
                        onclick="copyToClipboard('{{.Result.Data.Checksum}}', this)">
                        <div class="flex justify-between items-center mb-1">
                            <p class="text-xs text-gray-500 uppercase font-semibold">Checksum</p>
                            <span class="copy-feedback text-xs text-blue-600 font-bold opacity-0 group-hover:opacity-100 transition-opacity">
                                <i class="fa-regular fa-copy mr-1"></i>Copy
                            </span>
                        </div>
                        <p class="text-gray-800 font-mono text-xs break-all leading-relaxed">
                            {{.Result.Data.Checksum}}
                        </p>
                    </div>
                </div>
                
                <div class="mt-4 text-center">
                    <p class="text-sm text-gray-500 italic">{{.Result.Message}}</p>
                </div>

            {{else}}
                <!-- API returned success: false -->
                <div class="text-center py-8">
                    <div class="inline-block p-4 rounded-full bg-orange-100 text-orange-500 mb-3">
                        <i class="fa-solid fa-triangle-exclamation text-3xl"></i>
                    </div>
                    <h3 class="text-lg font-bold text-gray-700">Document Not Found or Error</h3>
                    <p class="text-gray-500 mt-2">{{.Result.Message}}</p>
                </div>
            {{end}}
        </div>
        {{end}}
    </div>

    <script>
        function copyToClipboard(text, element) {
            navigator.clipboard.writeText(text).then(() => {
                const feedback = element.querySelector('.copy-feedback');
                const originalText = feedback.innerHTML;
                
                // Change text to "Copied!" and force visibility
                feedback.innerHTML = '<i class="fa-solid fa-check mr-1"></i>Copied!';
                feedback.classList.remove('opacity-0', 'group-hover:opacity-100', 'text-blue-600');
                feedback.classList.add('opacity-100', 'text-green-600');

                setTimeout(() => {
                    // Revert changes
                    feedback.innerHTML = originalText;
                    feedback.classList.add('opacity-0', 'group-hover:opacity-100', 'text-blue-600');
                    feedback.classList.remove('opacity-100', 'text-green-600');
                }, 2000);
            }).catch(err => {
                console.error('Failed to copy:', err);
            });
        }
    </script>
    
    <style>
        @keyframes fade-in {
            from { opacity: 0; transform: translateY(10px); }
            to { opacity: 1; transform: translateY(0); }
        }
        .animate-fade-in {
            animation: fade-in 0.3s ease-out forwards;
        }
    </style>
</body>
</html>
`

// --- Handlers ---

func main() {
	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		log.Fatalf("Error parsing template: %v", err)
	}

	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found or error loading: %v", err)
	}

	// Handler for /check
	http.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {
		data := PageData{}

		// Get "key" from URL Query Parameters
		key := r.URL.Query().Get("key")

		// If key exists in URL, validate immediately
		if key != "" {
			data.ID = key
			data.Submitted = true

			// Call external API
			apiResp, err := checkValidity(key)
			if err != nil {
				data.Error = fmt.Sprintf("Failed to connect to validation server: %v", err)
			} else {
				data.Result = apiResp
			}
		}

		// Render the page
		type RenderData struct {
			PageData
			APIUrl string
		}

		baseURL := os.Getenv("API_URL")
		err := tmpl.Execute(w, RenderData{
			PageData: data,
			APIUrl:   baseURL,
		})

		if err != nil {
			log.Printf("Template execution error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	})

	// Redirect root path "/" to "/check" for convenience
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/check", http.StatusTemporaryRedirect)
	})

	port := fmt.Sprintf(":%s", os.Getenv("APP_PORT"))
	fmt.Printf("Server starting on http://localhost%s/check\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}

func checkValidity(id string) (*APIResponse, error) {
	// Dummy Data Interceptor
	if id == "test-123" {
		return &APIResponse{
			Success: true,
			Message: "Dummy Data Verification Successful (Test Mode)",
			Data: SignData{
				IsValid:          false,
				SignAt:           time.Now().Format(time.RFC3339),
				Provider:         "Global Sign Test Corp",
				Author:           "Jane Doe (Test User)",
				Checksum:         "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
				DocumentCoverURL: "https://upload.wikimedia.org/wikipedia/commons/thumb/8/87/PDF_file_icon.svg/1200px-PDF_file_icon.svg.png",
			},
		}, nil
	}

	client := &http.Client{Timeout: 10 * time.Second}

	baseURL := os.Getenv("API_URL")
	url := fmt.Sprintf("%s/v1/document/validity/%s", baseURL, id)
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 500 {
		return nil, fmt.Errorf("server returned status: %d", resp.StatusCode)
	}

	var result APIResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("error parsing response: %v", err)
	}

	return &result, nil
}
