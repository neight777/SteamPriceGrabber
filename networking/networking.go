package networking

import (
	"fmt"
	"io"
	"net/http"
)

type Data struct {
	Body   string
	Status int
}

func Get_request(endpoint string, client http.Client) Data {

	resp, err := client.Get(endpoint)
	if err != nil {
		fmt.Println(err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
	}
	defer resp.Body.Close()

	var response Data

	response.Body = string(body)
	response.Status = resp.StatusCode
	return response
}
