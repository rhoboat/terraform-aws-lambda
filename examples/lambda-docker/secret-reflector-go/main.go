package main

import (
	"context"
	"encoding/json"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

type Response events.APIGatewayProxyResponse

func HandleRequest(ctx context.Context, _ interface{}) (Response, error) {
	body := map[string]string{
		"secret_token": os.Getenv("SECRET_TOKEN"),
		"first":        os.Getenv("FIRST"),
		"second":       os.Getenv("SECOND"),
		"override":     os.Getenv("OVERRIDE"),
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return Response{StatusCode: 500}, err
	}
	return Response{Body: string(bodyBytes), StatusCode: 200}, nil
}

func main() {
	lambda.Start(HandleRequest)
}
