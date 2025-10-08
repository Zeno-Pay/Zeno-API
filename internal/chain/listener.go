package chain

import (
	"context"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/sammyklan3/zeno/internal/db"
	"github.com/sammyklan3/zeno/internal/db/models"
)

type BaseListener struct {
	client   *ethclient.Client
	repos    *db.Repositories
	isTestnet bool
	tokens   map[string]TokenInfo
}

func NewBaseListener(client *ethclient.Client, repos *db.Repositories, isTestnet bool, cfg *BaseConfig) *BaseListener {
	return &BaseListener{
		client:   client,
		repos:    repos,
		isTestnet: isTestnet,
		tokens:   BaseTokens(cfg, isTestnet),
	}
}

func (l *BaseListener) Start() {
	go func() {
		log.Println("🟢 Starting Base listener... (testnet:", l.isTestnet, ")")
		ctx := context.Background()

		headers := make(chan *types.Header)
		sub, err := l.client.SubscribeNewHead(ctx, headers)
		if err != nil {
			log.Fatalf("failed to subscribe to new heads: %v", err)
		}

		for {
			select {
			case err := <-sub.Err():
				log.Printf("⚠️ Listener error: %v", err)
				time.Sleep(5 * time.Second)
			case header := <-headers:
				block, err := l.client.BlockByHash(ctx, header.Hash())
				if err != nil {
					continue
				}
				l.processBlock(ctx, block)
			}
		}
	}()
}

func (l *BaseListener) processBlock(ctx context.Context, block *types.Block) {
    chainID, err := l.client.ChainID(ctx)
    if err != nil {
        log.Printf("⚠️ Could not fetch chain ID: %v", err)
        return
    }

    for _, tx := range block.Transactions() {
        // Get sender (from)
        from, err := types.Sender(types.NewLondonSigner(chainID), tx)
        if err != nil {
            continue
        }

        to := tx.To()
        if to == nil {
            continue
        }

        // Handle native ETH transfers
        if tx.Value().Cmp(big.NewInt(0)) > 0 {
            l.checkETHPayment(ctx, from.Hex(), to.Hex(), tx.Value(), tx.Hash().Hex())
        }

        // Handle ERC20 Transfers
        receipt, err := l.client.TransactionReceipt(ctx, tx.Hash())
        if err == nil {
            for _, logEntry := range receipt.Logs {
                l.checkUSDCTransfer(ctx, logEntry, from.Hex(), tx.Hash().Hex())
            }
        }
    }
}


func (l *BaseListener) checkETHPayment(ctx context.Context, sender, receiver string, value *big.Int, txHash string) {
	// Compare receiver against pending payments
	payments, _ := l.repos.Payment.ListByMerchant(ctx, "") // we'll later optimize by receiver index
	for _, p := range payments {
		if strings.EqualFold(p.Receiver, receiver) && p.Status == models.StatusPending {
			// Compare value
			// For now, assume p.Amount is ETH in Wei as string; TODO: handle conversion
			log.Printf("💰 ETH Payment detected: %s received %s from %s", receiver, p.Amount, sender)
			l.repos.Payment.UpdateStatus(ctx, txHash, models.StatusSuccess)
		}
	}
}

func (l *BaseListener) checkUSDCTransfer(ctx context.Context, logEntry *types.Log, sender, txHash string) {
	usdc, ok := l.tokens["USDC"]
	if !ok {
		return
	}
	if !strings.EqualFold(logEntry.Address.Hex(), usdc.Address) {
		return
	}

	// Decode Transfer(address,address,uint256)
	transferABI, _ := abi.JSON(strings.NewReader(`[{"anonymous":false,"inputs":[{"indexed":true,"name":"from","type":"address"},{"indexed":true,"name":"to","type":"address"},{"indexed":false,"name":"value","type":"uint256"}],"name":"Transfer","type":"event"}]`))
	event := struct {
		From  common.Address
		To    common.Address
		Value *big.Int
	}{}

	err := transferABI.UnpackIntoInterface(&event, "Transfer", logEntry.Data)
	if err != nil {
		return
	}

	// Check receiver
	payments, _ := l.repos.Payment.ListByMerchant(ctx, "")
	for _, p := range payments {
		if strings.EqualFold(p.Receiver, event.To.Hex()) && p.Status == models.StatusPending {
			log.Printf("💰 USDC Payment detected: %s received %s", event.To.Hex(), p.Amount)
			l.repos.Payment.UpdateStatus(ctx, txHash, models.StatusSuccess)
		}
	}
}
