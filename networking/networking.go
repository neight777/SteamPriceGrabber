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

func Get_request(endpoint string) Data {
	fmt.Println("request sent")
	resp, err := http.Get(endpoint)
	if err != nil {
		fmt.Println(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
	}

	var response Data

	response.Body = string(body)
	response.Status = resp.StatusCode
	return response
}
