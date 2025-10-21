package main

import (
	"encoding/json"
	"fmt"

	"github.com/twilio/twilio-go"
	api "github.com/twilio/twilio-go/rest/api/v2010"
)

// TwilioService simula a classe Python
type TwilioService struct{}

// NewTwilioService cria e retorna uma TwilioService
func NewTwilioService() *TwilioService {
	return &TwilioService{}
}

// SendWhatsappMessage orquestra o envio da mensagem.
// Agora recebe os parâmetros como structs tipadas e seguras.
func (s *TwilioService) SendWhatsappMessage(
	config *TwilioConfigPayload,
	messageInfo *TwilioMessageDataPayload,
) LambdaResponse {

	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: config.AccountSID,
		Password: config.AuthToken,
	})

	fromWhatsApp := fmt.Sprintf("whatsapp:+%s", config.FromPhone)
	toWhatsApp := fmt.Sprintf("whatsapp:+%s", messageInfo.ToPhone)

	var contentVariablesJSON string
	if len(messageInfo.ContentVariables) > 0 {
		jsonBytes, err := json.Marshal(messageInfo.ContentVariables)
		if err != nil {
			return buildErrorResponse(500, fmt.Sprintf("Error marshalling content_variables: %v", err))
		}
		contentVariablesJSON = string(jsonBytes)
	}

	params := &api.CreateMessageParams{}

	// Campos Obrigatórios
	params.SetFrom(fromWhatsApp)
	params.SetTo(toWhatsApp)
	params.SetContentSid(messageInfo.ContentSid)

	if contentVariablesJSON != "" {
		params.SetContentVariables(contentVariablesJSON)
	}
	if messageInfo.StatusCallback != "" {
		params.SetStatusCallback(messageInfo.StatusCallback)
	}

	message, err := client.Api.CreateMessage(params)

	if err != nil {
		return buildErrorResponse(401, fmt.Sprintf("Error sending WhatsApp message: %v", err))
	}

	dateSent := ""
	if message.DateSent != nil {
		dateSent = *message.DateSent
	}
	dateCreated := ""
	if message.DateCreated != nil {
		dateCreated = *message.DateCreated
	}
	dateUpdated := ""
	if message.DateUpdated != nil {
		dateUpdated = *message.DateUpdated
	}

	returnBody := TwilioResponseData{
		ID:           *message.Sid,
		APIVersion:   *message.ApiVersion,
		DateCreated:  dateCreated,
		DateUpdated:  dateUpdated,
		DateSent:     dateSent,
		Direction:    *message.Direction,
		ErrorCode:    message.ErrorCode,
		ErrorMessage: message.ErrorMessage,
		Price:        message.Price,
		PriceUnit:    message.PriceUnit,
		// Usando os dados de entrada limpos e não os do *message que não os contém em todos os casos
		ToPhone:          messageInfo.ToPhone,
		FromPhone:        config.FromPhone,
		AccountSID:       config.AccountSID,
		ContentSID:       messageInfo.ContentSid,
		ContentVariables: messageInfo.ContentVariables,
		Message:          *message.Body,
		Status:           *message.Status,
	}

	jsonBody, _ := json.Marshal(returnBody)

	return LambdaResponse{
		StatusCode: 200,
		Body:       jsonBody,
	}
}

// buildErrorResponse é um utilitário para criar respostas de erro
func buildErrorResponse(statusCode int, errorMessage string) LambdaResponse {
	errorBody := ErrorResponse{Error: errorMessage}
	jsonBody, _ := json.Marshal(errorBody)
	return LambdaResponse{
		StatusCode: statusCode,
		Body:       jsonBody,
	}
}

// checkBodyContent tenta descompactar uma string JSON em um map[string]interface{}
func checkBodyContent(body string) (map[string]interface{}, error) {
	var bodyMap map[string]interface{}
	if err := json.Unmarshal([]byte(body), &bodyMap); err != nil {
		return nil, fmt.Errorf("failed to unmarshal request body: %w", err)
	}
	return bodyMap, nil
}
