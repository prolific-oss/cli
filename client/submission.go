package client

import (
	"fmt"
	"net/http"
)

// GetSubmissions will return submission data for a given study.
func (c *Client) GetSubmissions(ID string, limit, offset int) (*ListSubmissionsResponse, error) {
	var response ListSubmissionsResponse

	url := fmt.Sprintf("/api/v1/studies/%s/submissions/?limit=%v&offset=%v", ID, limit, offset)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// RequestSubmissionReturn requests a participant to return a submission.
func (c *Client) RequestSubmissionReturn(ID string, reasons []string) (*RequestSubmissionReturnResponse, error) {
	var response RequestSubmissionReturnResponse

	payload := RequestSubmissionReturnPayload{
		Reasons: reasons,
	}

	url := fmt.Sprintf("/api/v1/submissions/%s/request-return/", ID)
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(payload).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// TransitionSubmission will transition a submission to a new state.
func (c *Client) TransitionSubmission(ID string, payload TransitionSubmissionPayload) (*TransitionSubmissionResponse, error) {
	var response TransitionSubmissionResponse

	url := fmt.Sprintf("/api/v1/submissions/%s/transition/", ID)
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(payload).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// BulkApproveSubmissions will bulk approve multiple submissions.
func (c *Client) BulkApproveSubmissions(payload BulkApproveSubmissionsPayload) error {
	url := "/api/v1/submissions/bulk-approve/"
	_, err := c.ExecuteBuilder().PostRequest(url).Body(payload).Execute()
	if err != nil {
		return err
	}

	return nil
}

// CreateBonusPayments creates bonus payment records for participants in a study.
func (c *Client) CreateBonusPayments(payload CreateBonusPaymentsPayload) (*CreateBonusPaymentsResponse, error) {
	var response CreateBonusPaymentsResponse

	url := "/api/v1/submissions/bonus-payments/"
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

// PayBonusPayments triggers asynchronous payment of previously created bonus records.
func (c *Client) PayBonusPayments(id string) error {
	url := fmt.Sprintf("/api/v1/bulk-bonus-payments/%s/pay/", id)
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Status(http.StatusAccepted).
		Execute()
	if err != nil {
		return err
	}

	return nil
}
