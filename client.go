package go_librelinkup

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	GlobalRegionURI = "https://api.libreview.io"
	EuroRegionURI   = "https://api-eu.libreview.io"
)

type Credentials struct {
	email string
	pass  string
}

type Client struct {
	region      string
	httpClient  http.Client
	credentials Credentials
}

// headerTransport wraps http.RoundTripper to add default headers
type headerTransport struct {
	base      http.RoundTripper
	token     string
	accountID string
}

func (t *headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("product", "llu.android")
	req.Header.Add("version", "4.16.0")

	// set variables needed after login.
	if t.token != "" {
		req.Header.Add("authorization", "Bearer "+t.token)
	}
	if t.accountID != "" {
		req.Header.Add("Account-Id", t.accountID)

	}

	return t.base.RoundTrip(req)
}

func NewClient(email, password string) *Client {
	transport := &headerTransport{
		base: http.DefaultTransport,
	}

	credentials := Credentials{
		email: email,
		pass:  password,
	}

	return &Client{
		region:      GlobalRegionURI,
		credentials: credentials,
		httpClient: http.Client{
			Transport: transport,
		},
	}
}

func (c *Client) GetToken() string {
	return c.httpClient.Transport.(*headerTransport).token
}

func (c *Client) Login() error {
	body := LoginRequest{
		Email:    c.credentials.email,
		Password: c.credentials.pass,
	}
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	res, err := c.httpClient.Post(GlobalRegionURI+endpointLogin, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}

	defer res.Body.Close()

	resData := LoginResponse{}
	if err := json.NewDecoder(res.Body).Decode(&resData); err != nil {
		return err
	}

	if transport, ok := c.httpClient.Transport.(*headerTransport); ok {
		transport.token = resData.Data.AuthTicket.Token
	}

	if transport, ok := c.httpClient.Transport.(*headerTransport); ok {
		transport.accountID = getAccountID(resData.Data.User.ID)
	}

	return nil
}

// GetConnections returns a list of all connections for the user, it'd use to get the patient ID and use it to get the graph data.
func (c *Client) GetConnections() (ConnectionsResponse, error) {
	res, err := c.httpClient.Get(GlobalRegionURI + endpointConnections)
	if err != nil {
		return ConnectionsResponse{}, err
	}

	defer res.Body.Close()

	var connections ConnectionsResponse
	if err := json.NewDecoder(res.Body).Decode(&connections); err != nil {
		return ConnectionsResponse{}, err
	}

	return connections, nil
}

func (c *Client) GetCgmData(connectionID string) (CGMResponse, error) {
	path := fmt.Sprintf("/llu/connections/%s/graph", connectionID)

	res, err := c.httpClient.Get(GlobalRegionURI + path)
	if err != nil {
		return CGMResponse{}, err
	}

	defer res.Body.Close()

	var graph CGMResponse
	if err := json.NewDecoder(res.Body).Decode(&graph); err != nil {
		return CGMResponse{}, err
	}

	return graph, nil
}

// getAccountID returns the account ID for the given user ID
func getAccountID(userID string) string {
	hash := sha256.Sum256([]byte(userID))
	return hex.EncodeToString(hash[:])
}
