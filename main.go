package main

import (
	"context"
	"encoding/json"
	"math/rand"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type Entry struct {
	ID   string `json:"id"`
	Data string `json:"data"`
	// Add other fields as needed
}

var (
	db        *dynamodb.Client
	tableName = os.Getenv("DYNAMO_TABLE")
)

func init() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		// In Lambda, failing early is fine if config can't load
		panic("unable to load AWS config: " + err.Error())
	}
	db = dynamodb.NewFromConfig(cfg)
}

func handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// Get ID from path parameters instead of query parameters
	id := req.PathParameters["id"]
	var entry Entry
	if id != "" {
		// Get entry by ID
		result, err := db.GetItem(ctx, &dynamodb.GetItemInput{
			TableName: aws.String(tableName),
			Key: map[string]types.AttributeValue{
				"id": &types.AttributeValueMemberS{Value: id},
			},
		})
		if err != nil || result.Item == nil || len(result.Item) == 0 {
			return events.APIGatewayProxyResponse{StatusCode: 404, Body: `{"error":"Not found"}`}, nil
		}
		err = attributevalue.UnmarshalMap(result.Item, &entry)
		if err != nil {
			return events.APIGatewayProxyResponse{StatusCode: 500, Body: `{"error":"Unmarshal error"}`}, nil
		}
	} else {
		// Scan all entries and pick a random one
		result, err := db.Scan(ctx, &dynamodb.ScanInput{
			TableName: aws.String(tableName),
		})
		if err != nil || len(result.Items) == 0 {
			return events.APIGatewayProxyResponse{StatusCode: 404, Body: `{"error":"No entries found"}`}, nil
		}
		// Pick a random entry
		idx := rand.Intn(len(result.Items))
		err = attributevalue.UnmarshalMap(result.Items[idx], &entry)
		if err != nil {
			return events.APIGatewayProxyResponse{StatusCode: 500, Body: `{"error":"Unmarshal error"}`}, nil
		}
	}
	body, _ := json.Marshal(entry)
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func main() {
	lambda.Start(handler)
}
