package gitlab

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

type GitLabClient struct {
	apiURL       string
	privateToken string
	client       *http.Client
}

func NewGitLabClient(apiURL, privateToken string) *GitLabClient {
	return &GitLabClient{
		apiURL:       apiURL,
		privateToken: privateToken,
		client:       &http.Client{},
	}
}

func (c *GitLabClient) request(method, endpoint string, body interface{}) ([]byte, error) {
	url := c.apiURL + endpoint

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.privateToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("GitLab API error: %s", string(data))
	}

	return data, nil
}
