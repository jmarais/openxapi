package example

import (
	"context"
	"os"
	"testing"
)

func TestRequest(t *testing.T) {
	apiKey := os.Getenv("BINANCE_API_KEY")
	apiSecret := os.Getenv("BINANCE_API_SECRET")

	ctx := context.Background()
	err := TryRequest(ctx, apiKey, apiSecret)
	if err != nil {
		panic(err)
	}
}
