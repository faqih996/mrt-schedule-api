// package client

// import (
// 	"errors"
// 	"io/ioutil"
// 	"net/http"
// )

// func DoRequest(client *http.Client, url string) ([]byte, error) {
// 	// hit url
// 	resp, err := client.Get(url)

// 	if err != nil {
// 		return nil, err
// 	}

// 	// ini mengembalikan response
// 	defer resp.Body.Close()

// 	if resp.StatusCode != http.StatusOK {
// 		return nil, errors.New("Unexpected status code: " + resp.Status)
// 	}

// 	// read body response
// 	body, err := ioutil.ReadAll(resp.Body)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return body, nil
// }

package client

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

func DoRequest(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	fmt.Println("Status:", resp.Status)
	fmt.Println("Content-Type:", resp.Header.Get("Content-Type"))
	fmt.Println("Response:", string(body[:min(len(body), 500)]))

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("unexpected status code: " + resp.Status)
	}

	return body, nil
}
