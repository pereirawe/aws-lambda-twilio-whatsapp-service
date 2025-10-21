package main

import "encoding/json"

// TwilioConfigPayload define a estrutura para a configuração do Twilio.
type TwilioConfigPayload struct {
	AccountSID string `json:"account_sid" validate:"required,startswith=AC,len=34"`
	AuthToken  string `json:"auth_token" validate:"required, len=32"`
	FromPhone  string `json:"from_phone" validate:"required"`
}

// TwilioMessageDataPayload define a estrutura para os dados da mensagem.
type TwilioMessageDataPayload struct {
	ToPhone          string            `json:"to_phone" validate:"required"`
	ContentSid       string            `json:"content_sid" validate:"required, len=34"`
	StatusCallback   string            `json:"status_callback,omitempty"`
	ContentVariables map[string]string `json:"content_variables"`
}

// LambdaInput é a estrutura principal para o payload de entrada da Lambda
type LambdaInput struct {
	TwilioConfig *TwilioConfigPayload      `json:"twilio_config"`
	MessageData  *TwilioMessageDataPayload `json:"message_data"`
}

// Estrutura para a resposta HTTP da Lambda (saída para o API Gateway)
type LambdaResponse struct {
	StatusCode int             `json:"statusCode"`
	Body       json.RawMessage `json:"body"`
}

// Estrutura para o corpo da resposta de sucesso do Twilio
type TwilioResponseData struct {
	ID               string            `json:"id"`
	APIVersion       string            `json:"api_version"`
	DateCreated      string            `json:"date_created"`
	DateUpdated      string            `json:"date_updated"`
	DateSent         string            `json:"date_sent"`
	Direction        string            `json:"direction"`
	ErrorCode        *int              `json:"error_code"`
	ErrorMessage     *string           `json:"error_message"`
	Price            *string           `json:"price"`
	PriceUnit        *string           `json:"price_unit"`
	ToPhone          string            `json:"to_phone"`
	FromPhone        string            `json:"from_phone"`
	AccountSID       string            `json:"account_sid"`
	ContentSID       string            `json:"content_sid"`
	ContentVariables map[string]string `json:"content_variables"`
	Message          string            `json:"message"`
	Status           string            `json:"status"`
}

// Estrutura de erro genérica
type ErrorResponse struct {
	Error string `json:"error"`
}
