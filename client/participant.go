package client

import "net/http"

// CreateTestParticipant creates a test participant for the researcher with the given email.
func (c *Client) CreateTestParticipant(email string) (*CreateTestParticipantResponse, error) {
	var response CreateTestParticipantResponse

	payload := struct {
		Email string `json:"email"`
	}{Email: email}

	url := "/api/v1/researchers/participants/"
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(payload).
		Status(http.StatusCreated).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}
