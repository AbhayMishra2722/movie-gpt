package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func AskGPT(apiKey, prompt string) (string, error) {

	url := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1/models/gemini-2.5-flash:generateContent?key=%s",
		apiKey,
	)
	// Gemini request body
	body := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": prompt},
				},
			},
		},
	}

	jsonBody, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	fmt.Println("STATUS:", resp.Status)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Check status
	if resp.StatusCode != 200 {
		var errResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errResp)
		return "", fmt.Errorf("Gemini error: %v", errResp)
	}

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return "", err
	}

	// DEBUG (optional)
	fmt.Println("GEMINI RESPONSE:", result)

	// Parse safely
	candidates, ok := result["candidates"].([]interface{})
	if !ok || len(candidates) == 0 {
		return "", fmt.Errorf("invalid Gemini response: %v", result)
	}

	content := candidates[0].(map[string]interface{})["content"].(map[string]interface{})
	parts := content["parts"].([]interface{})

	text := parts[0].(map[string]interface{})["text"].(string)

	return text, nil
}
