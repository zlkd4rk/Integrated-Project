package cliente

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type ClienteCorreo struct {
	BaseURL, Token string
	HTTP           *http.Client
}

func Nuevo(url string) *ClienteCorreo {
	return &ClienteCorreo{BaseURL: strings.TrimRight(url, "/"), HTTP: &http.Client{Timeout: 8 * time.Second}}
}
func (c *ClienteCorreo) Solicitud(method, path string, in, out any) error {
	var b bytes.Buffer
	if in != nil {
		if e := json.NewEncoder(&b).Encode(in); e != nil {
			return e
		}
	}
	r, e := http.NewRequest(method, c.BaseURL+path, &b)
	if e != nil {
		return e
	}
	r.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		r.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, e := c.HTTP.Do(r)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		var x map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&x)
		return fmt.Errorf("HTTP %d: %v", resp.StatusCode, x)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}
