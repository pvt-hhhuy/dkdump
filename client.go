package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.digikey.com"
	tokenURL       = "https://api.digikey.com/v1/oauth2/token"
)

// DKClient handles auth and HTTP calls.
type DKClient struct {
	ClientID, ClientSecret string
	BaseURL                string
	http                   *http.Client
	token                  string
	exp                    time.Time
	// Locale headers
	Site, Language, Currency, Customer string
}

// NewDKClient creates a client with sane defaults.
func NewDKClient(id, secret, base string) *DKClient {
	if base == "" {
		base = defaultBaseURL
	}
	return &DKClient{
		ClientID:     id,
		ClientSecret: secret,
		BaseURL:      strings.TrimRight(base, "/"),
		http:         &http.Client{Timeout: 30 * time.Second},
		Site:         "US", Language: "en", Currency: "USD", Customer: "0",
	}
}

// ensureToken fetches/refreshes OAuth2 client_credentials token.
func (c *DKClient) ensureToken(ctx context.Context) error {
	if c.token != "" && time.Now().Add(60*time.Second).Before(c.exp) {
		return nil
	}
	form := url.Values{
		"client_id":     {c.ClientID},
		"client_secret": {c.ClientSecret},
		"grant_type":    {"client_credentials"},
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(form.Encode()))
	req.Header.Set("User-Agent", "dkfetch/1.0 (+internal)")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("token %s: %s", resp.Status, string(b))
	}
	var tr struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return err
	}
	if tr.AccessToken == "" {
		return errors.New("empty access_token")
	}
	if tr.ExpiresIn == 0 {
		tr.ExpiresIn = 600
	}
	c.token = tr.AccessToken
	c.exp = time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)
	return nil
}

func (c *DKClient) addHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("X-DIGIKEY-Client-Id", c.ClientID)
	req.Header.Set("X-DIGIKEY-Locale-Site", c.Site)
	req.Header.Set("X-DIGIKEY-Locale-Language", c.Language)
	req.Header.Set("X-DIGIKEY-Locale-Currency", c.Currency)
	req.Header.Set("X-DIGIKEY-Customer-Id", c.Customer)
}

// ProductDetails calls GET /products/v4/search/{productNumber}/productdetails.
func (c *DKClient) ProductDetails(ctx context.Context, productNumber string) (*ProductDetailsResponse, int, error) {
	if err := c.ensureToken(ctx); err != nil {
		return nil, 0, err
	}
	u := c.BaseURL + "/products/v4/search/" + url.PathEscape(productNumber) + "/productdetails"
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	c.addHeaders(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		b, _ := io.ReadAll(resp.Body)
		return nil, resp.StatusCode, fmt.Errorf("productdetails %s: %s", resp.Status, string(b))
	}
	var out ProductDetailsResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, resp.StatusCode, err
	}
	return &out, resp.StatusCode, nil
}

// KeywordSearch (minimal): returns first DKPN if any.
func (c *DKClient) KeywordSearch(ctx context.Context, keyword string) (string, error) {
	if err := c.ensureToken(ctx); err != nil {
		return "", err
	}
	payload := map[string]any{"Keywords": keyword, "RecordCount": 1}
	buf := &bytes.Buffer{}
	_ = json.NewEncoder(buf).Encode(payload)

	u := c.BaseURL + "/products/v4/search/keyword"
	req, _ := http.NewRequestWithContext(ctx, "POST", u, buf)
	c.addHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("keywordsearch %s: %s", resp.Status, string(b))
	}
	var out struct {
		Products []struct {
			DKPN   string `json:"DigiKeyPartNumber"`
			DKProd string `json:"DigiKeyProductNumber"`
		} `json:"Products"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Products) == 0 {
		return "", errors.New("no match")
	}
	if out.Products[0].DKPN != "" {
		return out.Products[0].DKPN, nil
	}
	if out.Products[0].DKProd != "" {
		return out.Products[0].DKProd, nil
	}
	return "", errors.New("no dkpn in first result")
}

// LookupProduct tries ProductDetails first; if 404, falls back to KeywordSearch.
func (c *DKClient) LookupProduct(input string) (*ProductDetailsResponse, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, code, err := c.ProductDetails(ctx, input)
	if err == nil {
		return res, input, nil
	}
	if code == http.StatusNotFound {
		dkpn, e2 := c.KeywordSearch(ctx, input)
		if e2 != nil {
			return nil, "", e2
		}
		res2, _, e3 := c.ProductDetails(ctx, dkpn)
		return res2, dkpn, e3
	}
	return nil, "", err
}
