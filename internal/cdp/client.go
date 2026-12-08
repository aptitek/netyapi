package cdp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// FileUpload describes a multipart file upload executed via FormData inside Chrome.
type FileUpload struct {
	FieldName  string            `json:"fieldName"`
	FileName   string            `json:"fileName"`
	MimeType   string            `json:"mimeType"`
	Base64Data string            `json:"base64Data"`
	FormFields map[string]string `json:"formFields,omitempty"`
}

// Request describes an HTTP request executed inside the authenticated Chrome tab.
type Request struct {
	Method      string            `json:"method"`
	Path        string            `json:"path"`
	Body        string            `json:"body"`
	ContentType string            `json:"contentType"`
	AJAX        bool              `json:"ajax"`
	Headers     map[string]string `json:"headers,omitempty"`
	File        *FileUpload       `json:"file,omitempty"`
}

// Response is the decoded response returned by the browser fetch().
type Response struct {
	Status      int    `json:"status"`
	FinalURL    string `json:"finalUrl"`
	ContentType string `json:"contentType"`
	Body        string `json:"body"`
}

type targetInfo struct {
	Type                 string `json:"type"`
	Title                string `json:"title"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

// Client communicates with an open NetYParéo Chrome tab via CDP.
type Client struct {
	mu     sync.Mutex
	conn   *websocket.Conn
	nextID int
	tabURL string
}

// Connect discovers the NetYParéo tab on cdpHTTPURL (e.g. http://127.0.0.1:9222) and opens a WS session.
func Connect(ctx context.Context, cdpHTTPURL, hostFilter string) (*Client, error) {
	wsURL, tabURL, err := discoverTab(ctx, cdpHTTPURL, hostFilter)
	if err != nil {
		return nil, err
	}
	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, _, err := dialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("connexion websocket CDP: %w", err)
	}
	return &Client{conn: conn, tabURL: tabURL}, nil
}

// Close closes the underlying CDP WebSocket connection.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// TabURL returns the URL of the attached NetYParéo tab.
func (c *Client) TabURL() string {
	return c.tabURL
}

// Fetch executes a same-origin fetch() inside the authenticated Chrome tab.
func (c *Client) Fetch(ctx context.Context, req Request) (Response, error) {
	if req.Method == "" {
		req.Method = http.MethodGet
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return Response{}, err
	}
	expr := buildFetchExpression(string(payload))
	raw, err := c.evalJSON(ctx, expr)
	if err != nil {
		return Response{}, err
	}
	var resp Response
	if err := json.Unmarshal(raw, &resp); err != nil {
		return Response{}, fmt.Errorf("decodage reponse CDP: %w", err)
	}
	return resp, nil
}

func (c *Client) evalJSON(ctx context.Context, expr string) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.nextID++
	id := c.nextID

	if deadline, ok := ctx.Deadline(); ok {
		if err := c.conn.SetWriteDeadline(deadline); err != nil {
			return nil, fmt.Errorf("deadline ecriture CDP: %w", err)
		}
		if err := c.conn.SetReadDeadline(deadline); err != nil {
			return nil, fmt.Errorf("deadline lecture CDP: %w", err)
		}
	}

	msg := map[string]any{
		"id":     id,
		"method": "Runtime.evaluate",
		"params": map[string]any{
			"expression":    expr,
			"awaitPromise":  true,
			"returnByValue": true,
		},
	}
	if err := c.conn.WriteJSON(msg); err != nil {
		return nil, fmt.Errorf("envoi CDP: %w", err)
	}
	return c.readEvalResponse(id)
}

func (c *Client) readEvalResponse(expectedID int) (json.RawMessage, error) {
	for {
		var envelope struct {
			ID     int `json:"id"`
			Result struct {
				Result struct {
					Value json.RawMessage `json:"value"`
				} `json:"result"`
				ExceptionDetails *struct {
					Text string `json:"text"`
				} `json:"exceptionDetails"`
			} `json:"result"`
		}
		if err := c.conn.ReadJSON(&envelope); err != nil {
			return nil, fmt.Errorf("lecture CDP: %w", err)
		}
		if envelope.ID != expectedID {
			continue
		}
		if envelope.Result.ExceptionDetails != nil {
			return nil, fmt.Errorf("erreur JS dans Chrome: %s", envelope.Result.ExceptionDetails.Text)
		}
		return envelope.Result.Result.Value, nil
	}
}

func discoverTab(ctx context.Context, cdpHTTPURL, hostFilter string) (string, string, error) {
	endpoint := strings.TrimRight(cdpHTTPURL, "/") + "/json"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", "", err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("Chrome CDP injoignable sur %s (lancez 'netyapi chrome'): %w", endpoint, err)
	}
	defer res.Body.Close()

	var targets []targetInfo
	if err := json.NewDecoder(res.Body).Decode(&targets); err != nil {
		return "", "", fmt.Errorf("lecture targets CDP: %w", err)
	}
	return selectTarget(targets, hostFilter)
}

func selectTarget(targets []targetInfo, hostFilter string) (string, string, error) {
	filter := strings.ToLower(strings.TrimSpace(hostFilter))
	for _, t := range targets {
		if t.Type != "page" || t.WebSocketDebuggerURL == "" {
			continue
		}
		if filter == "" || strings.Contains(strings.ToLower(t.URL), filter) {
			return t.WebSocketDebuggerURL, t.URL, nil
		}
	}
	return "", "", fmt.Errorf("aucun onglet Chrome ouvert correspondant a %q", hostFilter)
}

func buildFetchExpression(reqJSON string) string {
	return fmt.Sprintf(`(async () => {
		const cfg = %s;
		const headers = Object.assign({}, cfg.headers || {});
		if (cfg.ajax) headers["X-Requested-With"] = "XMLHttpRequest";
		const init = { method: cfg.method, credentials: "same-origin", headers };
		if (cfg.file) {
			const fd = new FormData();
			for (const [k, v] of Object.entries(cfg.file.formFields || {})) fd.append(k, v);
			const bin = atob(cfg.file.base64Data);
			const bytes = new Uint8Array(bin.length);
			for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
			const blob = new Blob([bytes], { type: cfg.file.mimeType || "application/octet-stream" });
			fd.append(cfg.file.fieldName || "file", blob, cfg.file.fileName);
			init.body = fd;
		} else {
			if (cfg.contentType) headers["Content-Type"] = cfg.contentType;
			if (cfg.body) init.body = cfg.body;
		}
		const res = await fetch(cfg.path, init);
		const buf = await res.arrayBuffer();
		const ct = res.headers.get("content-type") || "";
		const isUTF8 = ct.toLowerCase().includes("utf-8") || ct.toLowerCase().includes("json");
		const body = new TextDecoder(isUTF8 ? "utf-8" : "windows-1252").decode(buf);
		return { status: res.status, finalUrl: res.url, contentType: ct, body };
	})()`, reqJSON)
}

// FindChromeBinary returns the first installed Chrome/Chromium executable name.
func FindChromeBinary() (string, error) {
	candidates := []string{
		"google-chrome-stable",
		"google-chrome",
		"chromium",
		"chromium-browser",
	}
	for _, bin := range candidates {
		if path, err := exec.LookPath(bin); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("aucun binaire Chrome/Chromium trouve dans le PATH")
}
