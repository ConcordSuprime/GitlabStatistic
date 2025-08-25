package gitlab

import (
	"encoding/json"
	"fmt"
)

func (c *GitLabClient) GetUsers() ([]User, error) {
	page := 1
	var allUsers []User

	for {
		endpoint := fmt.Sprintf("/users?per_page=100&page=%d", page)
		data, err := c.request("GET", endpoint, nil)

		if err != nil {
			return nil, err
		}

		var rawUsers []map[string]interface{}

		if err := json.Unmarshal(data, &rawUsers); err != nil {
			return nil, err
		}

		if len(rawUsers) == 0 {
			break
		}

		for _, u := range rawUsers {
			allUsers = append(allUsers, mapToUser(u))
		}

		page++
	}

	return allUsers, nil
}
