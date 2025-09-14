package client

import (
	"errors"
	"io"
	"net/http"
	"os"
)

// logic to do HTTP GET request
func DoGetRequest(client *http.Client, url string) ([]byte, error) {
	// logic to do HTTP request
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}

	// set headers
	whatsappBearerToken := os.Getenv("WHATSAPP_BEARER_TOKEN")
	resp.Header.Set("Authorization", "Bearer "+whatsappBearerToken)

	defer resp.Body.Close()

	// check if status code is 200
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("unexpected status code : " + resp.Status)
	}

	// read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// return response body
	return body, nil
}

// logic to do HTTP POST request
func DoPostRequest(client *http.Client, url string, payload io.Reader) ([]byte, error) {

	// logic to do HTTP POST request
	req, err := http.NewRequest("POST", url, payload)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	whatsappBearerToken := os.Getenv("WHATSAPP_BEARER_TOKEN")
	req.Header.Set("Authorization", "Bearer "+whatsappBearerToken)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	// check if status code is 200
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, errors.New("unexpected status code: " + resp.Status + " --- " + string(body))
	}

	// read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	print(string(body))

	// return response body
	return body, nil
}
