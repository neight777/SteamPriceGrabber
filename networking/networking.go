package networking

import (
	"fmt"
	"io"
	"net/http"
)

type Data struct {
	Body   string
	Status int
	Error  error
}

func Get_request(endpoint string, client http.Client) Data {
	var response Data

	resp, err := client.Get(endpoint)
	if err != nil {
		// Handle connection errors
		response.Error = fmt.Errorf("failed to make request: %w", err)
		response.Status = 0
		return response
	}
	defer resp.Body.Close() // Move defer right after successful response

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		// Handle body read errors
		response.Error = fmt.Errorf("failed to read response body: %w", err)
		response.Status = resp.StatusCode
		return response
	}

	response.Body = string(body)
	response.Status = resp.StatusCode
	response.Error = nil
	return response
}
