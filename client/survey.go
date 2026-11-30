package client

import (
	"fmt"
	"net/http"

	"github.com/prolific-oss/cli/model"
)

// GetSurveys will return the surveys for a researcher
func (c *Client) GetSurveys(researcherID string, limit, offset int) (*ListSurveysResponse, error) {
	var response ListSurveysResponse

	url := fmt.Sprintf("/api/v1/surveys/?researcher_id=%s&limit=%v&offset=%v", researcherID, limit, offset)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetSurvey will return the survey for the given survey ID
func (c *Client) GetSurvey(ID string) (*model.Survey, error) {
	var response model.Survey

	url := fmt.Sprintf("/api/v1/surveys/%s/", ID)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateSurvey will create a new survey
func (c *Client) CreateSurvey(survey model.CreateSurvey) (*CreateSurveyResponse, error) {
	var response CreateSurveyResponse

	url := "/api/v1/surveys/"
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(survey).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// DeleteSurvey will delete the survey with the given ID
func (c *Client) DeleteSurvey(ID string) error {
	url := fmt.Sprintf("/api/v1/surveys/%s/", ID)
	_, err := c.ExecuteBuilder().
		DeleteRequest(url).
		Status(http.StatusNoContent).
		Execute()
	if err != nil {
		return err
	}

	return nil
}

// GetSurveyResponses will return all responses for a survey
func (c *Client) GetSurveyResponses(surveyID string, limit, offset int) (*ListSurveyResponsesResponse, error) {
	var response ListSurveyResponsesResponse

	url := fmt.Sprintf("/api/v1/surveys/%s/responses/?limit=%v&offset=%v", surveyID, limit, offset)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetSurveyResponse will return a single survey response
func (c *Client) GetSurveyResponse(surveyID, responseID string) (*model.SurveyResponse, error) {
	var response model.SurveyResponse

	url := fmt.Sprintf("/api/v1/surveys/%s/responses/%s", surveyID, responseID)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateSurveyResponse will create a new survey response
func (c *Client) CreateSurveyResponse(surveyID string, surveyResponse model.CreateSurveyResponseRequest) (*CreateSurveyResponseResponse, error) {
	var response CreateSurveyResponseResponse

	url := fmt.Sprintf("/api/v1/surveys/%s/responses/", surveyID)
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(surveyResponse).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// DeleteSurveyResponse will delete a single survey response
func (c *Client) DeleteSurveyResponse(surveyID, responseID string) error {
	url := fmt.Sprintf("/api/v1/surveys/%s/responses/%s", surveyID, responseID)
	_, err := c.ExecuteBuilder().
		DeleteRequest(url).
		Status(http.StatusNoContent).
		Execute()
	if err != nil {
		return err
	}

	return nil
}

// DeleteAllSurveyResponses will delete all responses for a survey
func (c *Client) DeleteAllSurveyResponses(surveyID string) error {
	url := fmt.Sprintf("/api/v1/surveys/%s/responses/", surveyID)
	_, err := c.ExecuteBuilder().
		DeleteRequest(url).
		Status(http.StatusNoContent).
		Execute()
	if err != nil {
		return err
	}

	return nil
}

// GetSurveyResponseSummary will return the response summary for a survey
func (c *Client) GetSurveyResponseSummary(surveyID string) (*model.SurveySummary, error) {
	var response model.SurveySummary

	url := fmt.Sprintf("/api/v1/surveys/%s/responses/summary/", surveyID)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}
