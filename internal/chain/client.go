package chain

import (
	"context"
	"log"

	"github.com/ethereum/go-ethereum/ethclient"
)

func NewClient(rpcURL string) *ethclient.Client {
	client, err := ethclient.DialContext(context.Background(), rpcURL)
	if err != nil {
		log.Fatalf("Failed to connect to RPC: %v", err)
	}
	return client
}
