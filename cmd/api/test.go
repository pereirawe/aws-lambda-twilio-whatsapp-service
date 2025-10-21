package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

// get the environment variables from .env file on the project root

func init() {
	err := LoadEnvFile()
	if err != nil {
		fmt.Printf("Erro ao carregar o arquivo .env: %v\n", err)
	}
}

func LoadEnvFile() error {
	envFilePath := ".env"
	if _, err := os.Stat(envFilePath); os.IsNotExist(err) {
		return fmt.Errorf("arquivo .env não encontrado em %s", envFilePath)
	}

	file, err := os.Open(envFilePath)
	if err != nil {
		return fmt.Errorf("erro ao abrir o arquivo .env: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Ignora linhas vazias ou comentários
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Divide a linha no primeiro '=', para lidar com valores que contêm '='
		if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			os.Setenv(key, value)
		}
	}

	return scanner.Err()
}

func testLocal() {
	fmt.Println("--- Executando em Modo de Teste Local ---")

	fmt.Println("--- Parámetros de Teste ---")
	// Carrega as variáveis de ambiente após o init() ter sido executado.
	// Isso garante que o .env foi lido e as variáveis estão disponíveis.
	testAccountSID := os.Getenv("TEST_ACCOUNT_SID")
	testAuthToken := os.Getenv("TEST_AUTH_TOKEN")
	testFromPhone := os.Getenv("TEST_FROM_PHONE")
	testToPhone := os.Getenv("TEST_TO_PHONE")
	testContentSID := os.Getenv("TEST_CONTENT_SID")
	testContentVariables := os.Getenv("TEST_CONTENT_VARIABLES")

	fmt.Println("- AccountSID:", testAccountSID)
	fmt.Println("- AuthToken:", testAuthToken)
	fmt.Println("- FromPhone:", testFromPhone)
	fmt.Println("- ToPhone:", testToPhone)
	fmt.Println("- ContentSID:", testContentSID)
	fmt.Println("- ContentVariables:", testContentVariables)

	testBody := `
        {
            "twilio_config": {
                "account_sid": "` + testAccountSID + `",
                "auth_token": "` + testAuthToken + `",
                "from_phone": "` + testFromPhone + `"
            },
            "message_data": {
                "to_phone": "` + testToPhone + `",
                "content_sid": "` + testContentSID + `",
                "content_variables": ` + testContentVariables + `
            }
        }`

	mockEvent := events.APIGatewayProxyRequest{
		Body: testBody,
	}

	response, err := Handler(context.TODO(), mockEvent)

	if err != nil {
		fmt.Printf("Erro na execução local: %v\n", err)
	} else {
		fmt.Printf("Status Code: %d\n", response.StatusCode)
		fmt.Printf("Body: %s\n", string(response.Body))
	}

	fmt.Println("--- Teste Local Concluído ---")
}
