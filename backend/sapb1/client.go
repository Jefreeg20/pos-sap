package sapb1

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"sync"
	"time"
)

type Settings struct {
	Enabled      bool   `json:"enabled"`
	BaseURL      string `json:"baseUrl"` // https://server:50000/b1s/v1
	CompanyDB    string `json:"companyDB"`
	UserName     string `json:"userName"`
	Password     string `json:"password"`
	Warehouse    string `json:"warehouse"` // WhsCode default
	CashAccount  string `json:"cashAccount"`
	CardAccount  string `json:"cardAccount"`
	TransferAcct string `json:"transferAccount"`
	TaxCode      string `json:"taxCode"`
	InsecureTLS  bool   `json:"insecureTLS"`
	Language     int    `json:"language"`
}

type Client struct {
	mu         sync.Mutex
	settings   Settings
	http       *http.Client
	loggedIn   bool
	session    string
	lastErr    string
	lastSync   time.Time
	lastPing   time.Time
	lastPingMs int64
	aliveStop  chan struct{}
	aliveOnce  sync.Once
}

type LoginRequest struct {
	CompanyDB string `json:"CompanyDB"`
	UserName  string `json:"UserName"`
	Password  string `json:"Password"`
	Language  int    `json:"Language,omitempty"`
}

type LoginResponse struct {
	SessionId string `json:"SessionId"`
}

type SLError struct {
	Error struct {
		Code    int `json:"code"`
		Message struct {
			Value string `json:"value"`
		} `json:"message"`
	} `json:"error"`
}

func NewClient(s Settings) *Client {
	jar, _ := cookiejar.New(nil)
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: s.InsecureTLS},
	}
	return &Client{
		settings: s,
		http: &http.Client{
			Timeout:   60 * time.Second,
			Jar:       jar,
			Transport: tr,
		},
	}
}

func (c *Client) UpdateSettings(s Settings) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.settings = s
	jar, _ := cookiejar.New(nil)
	c.http = &http.Client{
		Timeout: 60 * time.Second,
		Jar:     jar,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: s.InsecureTLS},
		},
	}
	c.loggedIn = false
	c.session = ""
}

func (c *Client) GetSettings() Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.settings
	s.Password = "" // no exponer
	return s
}

func (c *Client) Enabled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.settings.Enabled && c.settings.BaseURL != ""
}

func (c *Client) Status() map[string]interface{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	return map[string]interface{}{
		"enabled":    c.settings.Enabled,
		"baseUrl":    c.settings.BaseURL,
		"companyDB":  c.settings.CompanyDB,
		"userName":   c.settings.UserName,
		"warehouse":  c.settings.Warehouse,
		"loggedIn":   c.loggedIn,
		"connected":  c.loggedIn && c.lastErr == "",
		"lastError":  c.lastErr,
		"lastSync":   c.lastSync,
		"lastPing":   c.lastPing,
		"latencyMs":  c.lastPingMs,
	}
}

// Ping mantiene la sesión Service Layer viva y mide latencia.
func (c *Client) Ping() error {
	start := time.Now()
	_, _, err := c.Do("GET", "/Items?$select=ItemCode&$top=1", nil)
	c.mu.Lock()
	c.lastPingMs = time.Since(start).Milliseconds()
	c.lastPing = time.Now()
	if err != nil {
		c.lastErr = err.Error()
		c.loggedIn = false
	}
	c.mu.Unlock()
	return err
}

// StartKeepAlive re-loguea / hace ping periódico para conexión en tiempo real.
func (c *Client) StartKeepAlive(every time.Duration) {
	if every < 15*time.Second {
		every = 45 * time.Second
	}
	c.aliveOnce.Do(func() {
		c.aliveStop = make(chan struct{})
		go func() {
			ticker := time.NewTicker(every)
			defer ticker.Stop()
			_ = c.Ping()
			for {
				select {
				case <-ticker.C:
					if !c.Enabled() {
						continue
					}
					_ = c.Ping()
				case <-c.aliveStop:
					return
				}
			}
		}()
	})
}

func (c *Client) Login() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loginLocked()
}

func (c *Client) loginLocked() error {
	if !c.settings.Enabled {
		return fmt.Errorf("integración SAP B1 deshabilitada")
	}
	if c.settings.BaseURL == "" {
		return fmt.Errorf("configure la URL del Service Layer")
	}
	body, _ := json.Marshal(LoginRequest{
		CompanyDB: c.settings.CompanyDB,
		UserName:  c.settings.UserName,
		Password:  c.settings.Password,
		Language:  c.settings.Language,
	})
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(c.settings.BaseURL, "/")+"/Login", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		c.lastErr = err.Error()
		c.loggedIn = false
		return fmt.Errorf("conexión Service Layer: %w", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		c.lastErr = parseSLError(data)
		c.loggedIn = false
		return fmt.Errorf("login B1: %s", c.lastErr)
	}
	var lr LoginResponse
	_ = json.Unmarshal(data, &lr)
	c.session = lr.SessionId
	c.loggedIn = true
	c.lastErr = ""
	return nil
}

func (c *Client) Logout() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.loggedIn {
		_, _, _ = c.doLocked(http.MethodPost, "/Logout", nil)
	}
	c.loggedIn = false
	c.session = ""
}

func (c *Client) Do(method, path string, payload interface{}) ([]byte, int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.loggedIn {
		if err := c.loginLocked(); err != nil {
			return nil, 0, err
		}
	}
	data, code, err := c.doLocked(method, path, payload)
	if code == 401 || code == 301 || code == 302 {
		if err2 := c.loginLocked(); err2 != nil {
			return nil, code, err2
		}
		return c.doLocked(method, path, payload)
	}
	return data, code, err
}

func (c *Client) doLocked(method, path string, payload interface{}) ([]byte, int, error) {
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, 0, err
		}
		body = bytes.NewReader(b)
	}
	url := strings.TrimRight(c.settings.BaseURL, "/") + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		c.lastErr = err.Error()
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		c.lastErr = parseSLError(data)
		return data, resp.StatusCode, fmt.Errorf(c.lastErr)
	}
	return data, resp.StatusCode, nil
}

func (c *Client) Warehouse() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.settings.Warehouse == "" {
		return "01"
	}
	return c.settings.Warehouse
}

func (c *Client) TaxCode() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := strings.TrimSpace(c.settings.TaxCode)
	if t == "" || strings.EqualFold(t, "IGV") {
		return "IVA" // Sales Tax Code Chile / SBOWI
	}
	return t
}

// ResolveLineTaxCode elige TaxCode de línea o el default de compañía (IVA).
func (c *Client) ResolveLineTaxCode(lineTax string) string {
	t := strings.TrimSpace(lineTax)
	if t == "" || strings.EqualFold(t, "IGV") {
		return c.TaxCode()
	}
	return t
}

func (c *Client) AccountForMethod(method string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch method {
	case "card":
		if c.settings.CardAccount != "" {
			return c.settings.CardAccount
		}
	case "transfer":
		if c.settings.TransferAcct != "" {
			return c.settings.TransferAcct
		}
	}
	if c.settings.CashAccount != "" {
		return c.settings.CashAccount
	}
	return "1-1-010-10-001" // Caja Moneda Nacional (CLP) en SBOWI
}

// CashAccountForCurrency elige cuenta de caja compatible con la moneda del pago.
// En SBOWI: 1-1-010-10-001 = CLP, 1-1-010-10-002 = USD. No hay caja EUR.
func (c *Client) CashAccountForCurrency(currency string) string {
	c.mu.Lock()
	cfgCash := c.settings.CashAccount
	c.mu.Unlock()
	cur := currency
	if cur == "" || cur == "##" {
		cur = c.LocalCurrency()
		if cur == "" {
			cur = "CLP"
		}
	}
	switch cur {
	case "CLP":
		if cfgCash != "" && cfgCash != "_SYS00000000001" {
			return cfgCash
		}
		return "1-1-010-10-001"
	case "USD":
		return "1-1-010-10-002"
	default:
		// monedas sin caja (p.ej. EUR): no forzar cuenta CLP
		if cfgCash != "" && cfgCash != "_SYS00000000001" {
			return cfgCash
		}
		return ""
	}
}

func (c *Client) MarkSynced() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastSync = time.Now()
}

func parseSLError(data []byte) string {
	var e SLError
	if json.Unmarshal(data, &e) == nil && e.Error.Message.Value != "" {
		return e.Error.Message.Value
	}
	s := strings.TrimSpace(string(data))
	if s == "" {
		return "error Service Layer"
	}
	if len(s) > 300 {
		return s[:300]
	}
	return s
}
