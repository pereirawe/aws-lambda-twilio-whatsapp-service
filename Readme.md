# Basic CLI Commands

## Run Locally

```bash
cd /cmd/api/
LOCAL_TEST=true go run *.go
```

## Build for Deployment

```bash
cd /cmd/api/
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap main.go models.go twilioservice.go test.go
zip deployment.zip bootstrap
```

## Deploy to AWS Lambda

```bash
aws lambda update-function-code --function-name your-lambda-function-name --zip-file fileb://deployment.zip
```
