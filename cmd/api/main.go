package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func Handler(ctx context.Context, event events.APIGatewayProxyRequest) (LambdaResponse, error) {
	var inputData LambdaInput

	if event.Body == "" {
		return buildErrorResponse(401, "Request body is empty"), nil
	}

	err := json.Unmarshal([]byte(event.Body), &inputData)

	if err != nil || (inputData.TwilioConfig == nil || inputData.MessageData == nil) {

		bodyMap, checkErr := checkBodyContent(event.Body)
		if checkErr == nil {
			if nestedBodyVal, ok := bodyMap["body"]; ok {
				nestedBodyStr, ok := nestedBodyVal.(string)
				if ok {
					if err = json.Unmarshal([]byte(nestedBodyStr), &inputData); err == nil {
					}
				} else {
					jsonBytes, _ := json.Marshal(nestedBodyVal)
					if err = json.Unmarshal(jsonBytes, &inputData); err == nil {
					}
				}
			}
		}

		if err != nil || (inputData.TwilioConfig == nil || inputData.MessageData == nil) {
			return buildErrorResponse(401, fmt.Sprintf("Unsupported body format or failed to parse: %v", err)), nil
		}
	}

	if inputData.TwilioConfig.AccountSID == "" || inputData.TwilioConfig.AuthToken == "" || inputData.TwilioConfig.FromPhone == "" {
		return buildErrorResponse(401, "Missing required fields in twilio_config (account_sid, auth_token, from_phone)."), nil
	}

	if inputData.MessageData.ToPhone == "" || inputData.MessageData.ContentSid == "" {
		return buildErrorResponse(401, "Missing required fields in message_data (to_phone, content_sid)."), nil
	}

	twilioService := NewTwilioService()
	response := twilioService.SendWhatsappMessage(inputData.TwilioConfig, inputData.MessageData)

	return response, nil
}

func main() {

	// * Para rodar localmente, execute: LOCAL_TEST=true go run *.go
	if os.Getenv("LOCAL_TEST") == "true" {
		testLocal()
		return
	}

	lambda.Start(Handler)
}
