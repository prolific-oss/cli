package client

import (
	"fmt"
	"net/url"
)

// GetMessages will return the messages for the authenticated user
func (c *Client) GetMessages(userID *string, createdAfter *string) (*ListMessagesResponse, error) {
	var response ListMessagesResponse

	if userID == nil && createdAfter == nil {
		return nil, fmt.Errorf("either userID or createdAfter must be provided")
	}

	baseURL := "/api/v1/messages/"
	params := url.Values{}

	if userID != nil {
		params.Add("user_id", *userID)
	}

	if createdAfter != nil {
		params.Add("created_after", *createdAfter)
	}

	url := baseURL + "?" + params.Encode()

	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// SendMessage will send a message
func (c *Client) SendMessage(body string, recipientID string, studyID string) error {
	payload := SendMessagePayload{
		RecipientID: recipientID,
		StudyID:     studyID,
		Body:        body,
	}

	url := "/api/v1/messages/"
	_, err := c.ExecuteBuilder().PostRequest(url).Body(payload).Execute()
	if err != nil {
		return err
	}

	return nil
}

// GetUnreadMessages will return the unread messages for the authenticated user
func (c *Client) GetUnreadMessages() (*ListUnreadMessagesResponse, error) {
	var response ListUnreadMessagesResponse

	url := "/api/v1/messages/unread/"

	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// BulkSendMessage will send a message to multiple participants
func (c *Client) BulkSendMessage(ids []string, body, studyID string) error {
	payload := BulkSendMessagePayload{
		IDs:     ids,
		Body:    body,
		StudyID: studyID,
	}

	url := "/api/v1/messages/bulk/"
	_, err := c.ExecuteBuilder().PostRequest(url).Body(payload).Execute()
	if err != nil {
		return err
	}

	return nil
}

// SendGroupMessage will send a message to a participant group
func (c *Client) SendGroupMessage(participantGroupID, body string, studyID *string) error {
	payload := SendGroupMessagePayload{
		ParticipantGroupID: participantGroupID,
		Body:               body,
	}

	if studyID != nil {
		payload.StudyID = *studyID
	}

	url := "/api/v1/messages/participant-group/"
	_, err := c.ExecuteBuilder().PostRequest(url).Body(payload).Execute()
	if err != nil {
		return err
	}

	return nil
}
