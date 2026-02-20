package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"
)

// hostInfo holds information about the current host.
type hostInfo struct {
	Hostname         string `json:"hostname"`
	PhysicalHostname string `json:"physical_hostname"`
	OS               string `json:"os"`
	Arch             string `json:"arch"`
	Timestamp        string `json:"timestamp"`
}

// getPhysicalHostname tries to resolve the physical host name via:
//  1. PHYSICAL_HOSTNAME environment variable
//  2. /host_hostname file (bind-mounted from the Docker host's /etc/hostname)
//  3. Falls back to "N/A"
func getPhysicalHostname() string {
	if v := os.Getenv("PHYSICAL_HOSTNAME"); v != "" {
		return strings.TrimSpace(v)
	}
	data, err := os.ReadFile("/host_hostname")
	if err == nil {
		return strings.TrimSpace(string(data))
	}
	return "N/A"
}

func getHostInfo() hostInfo {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	return hostInfo{
		Hostname:         hostname,
		PhysicalHostname: getPhysicalHostname(),
		OS:               runtime.GOOS,
		Arch:             runtime.GOARCH,
		Timestamp:        time.Now().UTC().Format(time.RFC3339),
	}
}

// loggingMiddleware wraps a handler and logs each request.
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		log.Printf("%s %s %s — %s", r.Method, r.URL.Path, r.RemoteAddr, time.Since(start))
	}
}

// rootHandler returns a styled HTML page with host information.
func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	info := getHostInfo()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>whostname</title>
  <link rel="preconnect" href="https://fonts.googleapis.com" />
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin />
  <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700&family=JetBrains+Mono:wght@400;700&display=swap" rel="stylesheet" />
  <style>
    *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

    :root {
      --bg:       #0d1117;
      --surface:  #161b22;
      --border:   #30363d;
      --accent:   #58a6ff;
      --accent2:  #3fb950;
      --accent3:  #f0883e;
      --text:     #e6edf3;
      --muted:    #8b949e;
    }

    body {
      background: var(--bg);
      color: var(--text);
      font-family: 'Inter', sans-serif;
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 2rem;
    }

    .card {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 16px;
      padding: 2.5rem 3rem;
      max-width: 520px;
      width: 100%%;
      box-shadow: 0 0 60px rgba(88,166,255,.08);
    }

    .logo {
      display: flex;
      align-items: center;
      gap: .6rem;
      margin-bottom: 2rem;
    }

    .logo svg { flex-shrink: 0; }

    .logo span {
      font-size: 1.1rem;
      font-weight: 700;
      color: var(--accent);
      letter-spacing: .5px;
    }

    .host-block {
      margin-bottom: 2rem;
    }

    .host-label {
      font-size: .65rem;
      font-weight: 600;
      color: var(--muted);
      text-transform: uppercase;
      letter-spacing: .1em;
      margin-bottom: .3rem;
    }

    h1, h2 {
      font-weight: 700;
      font-family: 'JetBrains Mono', monospace;
      word-break: break-all;
      line-height: 1.15;
    }

    h1 { font-size: 2.4rem; color: var(--accent); }
    h2 { font-size: 1.7rem; color: var(--accent3); }

    .divider {
      border: none;
      border-top: 1px solid var(--border);
      margin: 1.5rem 0;
    }

    .info-grid {
      display: grid;
      gap: .85rem;
    }

    .info-row {
      display: flex;
      align-items: baseline;
      gap: .75rem;
      background: var(--bg);
      border: 1px solid var(--border);
      border-radius: 10px;
      padding: .75rem 1rem;
    }

    .info-label {
      font-size: .7rem;
      font-weight: 600;
      color: var(--muted);
      text-transform: uppercase;
      letter-spacing: .06em;
      white-space: nowrap;
      min-width: 100px;
    }

    .info-value {
      font-family: 'JetBrains Mono', monospace;
      font-size: .9rem;
      color: var(--accent2);
    }

    .footer {
      margin-top: 2rem;
      font-size: .75rem;
      color: var(--muted);
      text-align: center;
    }

    .footer a { color: var(--accent); text-decoration: none; }
    .footer a:hover { text-decoration: underline; }

    @keyframes pulse {
      0%%, 100%% { box-shadow: 0 0 0 0 rgba(88,166,255,.3); }
      50%%        { box-shadow: 0 0 0 8px rgba(88,166,255,0); }
    }

    .card { animation: pulse 4s ease-in-out infinite; }
  </style>
</head>
<body>
  <div class="card">
    <div class="logo">
      <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="#58a6ff" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <rect x="2" y="3" width="20" height="14" rx="2"/><path d="M8 21h8M12 17v4"/>
      </svg>
      <span>whostname</span>
    </div>

    <div class="host-block">
      <p class="host-label">🐳 Container / Process</p>
      <h1>%s</h1>
    </div>

    <div class="host-block">
      <p class="host-label">🖥️ Physical Host</p>
      <h2>%s</h2>
    </div>

    <hr class="divider" />

    <div class="info-grid">
      <div class="info-row">
        <span class="info-label">OS</span>
        <span class="info-value">%s</span>
      </div>
      <div class="info-row">
        <span class="info-label">Arch</span>
        <span class="info-value">%s</span>
      </div>
      <div class="info-row">
        <span class="info-label">Time</span>
        <span class="info-value">%s</span>
      </div>
    </div>

    <p class="footer">
      Raw: <a href="/raw">/raw</a> &nbsp;·&nbsp; Health: <a href="/health">/health</a>
    </p>
  </div>
</body>
</html>
`, info.Hostname, info.PhysicalHostname, info.OS, info.Arch, info.Timestamp)
}

// rawHandler returns container and physical hostname as plain text.
func rawHandler(w http.ResponseWriter, r *http.Request) {
	info := getHostInfo()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "container: %s\nphysical:  %s\n", info.Hostname, info.PhysicalHostname)
}

// healthHandler returns a JSON health check response.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", loggingMiddleware(rootHandler))
	mux.HandleFunc("/raw", loggingMiddleware(rawHandler))
	mux.HandleFunc("/health", loggingMiddleware(healthHandler))

	addr := ":" + port
	log.Printf("whostname listening on http://0.0.0.0%s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
