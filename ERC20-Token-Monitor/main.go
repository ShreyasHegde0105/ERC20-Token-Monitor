package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	// "os"git iniy
	"strconv"
	"strings"
	"time"
	"sync"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gorilla/mux"

	"erc20-token-monitor/database"
	"erc20-token-monitor/models"
)

var (
	erc20ABI abi.ABI
	config   *Config
	client   *ethclient.Client
	db       *database.Database
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Count   int         `json:"count,omitempty"`
}

type MonitorRequest struct {
	TokenAddress string `json:"token_address"`
	StartBlock   uint64 `json:"start_block"`
	EndBlock     uint64 `json:"end_block"`
}

type TransactionResponse struct {
	TxHash       string `json:"tx_hash"`
	TokenAddress string `json:"token_address"`
	FromAddress  string `json:"from_address"`
	ToAddress    string `json:"to_address"`
	Value        string `json:"value"`
	BlockNumber  uint64 `json:"block_number"`
	BlockHash    string `json:"block_hash"`
	LogIndex     uint   `json:"log_index"`
	Timestamp    string `json:"timestamp"`
}

type BalanceResponse struct {
	WalletAddress string `json:"wallet_address"`
	TokenAddress  string `json:"token_address"`
	Balance       string `json:"balance"`
}

func init() {
	var err error
	erc20ABI, err = abi.JSON(strings.NewReader(`[{"anonymous":false,"inputs":[{"indexed":true,"name":"from","type":"address"},{"indexed":true,"name":"to","type":"address"},{"indexed":false,"name":"value","type":"uint256"}],"name":"Transfer","type":"event"}]`))
	if err != nil {
		panic("Failed to parse ERC20 ABI")
	}
}

func ParseTransferLog(log types.Log) (from, to common.Address, value *big.Int, err error) {
	from = common.HexToAddress(log.Topics[1].Hex())
	to = common.HexToAddress(log.Topics[2].Hex())

	var event struct {
		Value *big.Int
	}

	err = erc20ABI.UnpackIntoInterface(&event, "Transfer", log.Data)
	if err != nil {
		return from, to, nil, err
	}

	return from, to, event.Value, nil
}

func main() {
	var err error
	// Load configuration
	config = LoadConfig()
	log.Printf("Using INFURA_URL: %s", config.Ethereum.InfuraURL)
	// Initialize database connection
	db, err = database.NewConnection(
		config.Database.Host,
		config.Database.User,
		config.Database.Password,
		config.Database.DBName,
		config.Database.Port,
	)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer func() {
		sqlDB, err := db.DB.DB()
		if err == nil {
			sqlDB.Close()
		}
	}()

	// Auto-migrate database tables
	if err := db.AutoMigrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("Database migration completed")

	// Validate Infura URL
	if config.Ethereum.InfuraURL == "" {
		log.Fatal("INFURA_URL environment variable is required")
	}

	// Ethereum client setup
	client, err = ethclient.Dial(config.Ethereum.InfuraURL)
	if err != nil {
		log.Fatal("Failed to connect to the Ethereum client:", err)
	}

	// Setup HTTP router
	router := mux.NewRouter()

	// API Routes
	router.HandleFunc("/api/check", healthCheckHandler).Methods("GET")
	router.HandleFunc("/api/monitor", monitorTokenHandler).Methods("POST")
	router.HandleFunc("/api/transactions", getTransactionsHandler).Methods("GET")
	router.HandleFunc("/api/transactions/count", getTransactionCountHandler).Methods("GET")
	router.HandleFunc("/api/transactions/{tokenAddress}", getTransactionsByTokenHandler).Methods("GET")
	router.HandleFunc("/api/wallet/{walletAddress}/transactions", getTransactionsByWalletHandler).Methods("GET")
	router.HandleFunc("/api/wallet/{walletAddress}/balance/{tokenAddress}", getWalletBalanceHandler).Methods("GET")

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Starting API server on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}

// HTTP Handlers

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Message: "API is running",
	})
}

func monitorTokenHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req MonitorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.TokenAddress == "" {
		http.Error(w, "Token address is required", http.StatusBadRequest)
		return
	}

	if req.StartBlock >= req.EndBlock {
		http.Error(w, "Start block must be less than end block", http.StatusBadRequest)
		return
	}

const chunk = 1000
const maxConcurrent = 3 
var allTransactions []models.TokenTransaction
var allResponses []TransactionResponse
var wg sync.WaitGroup
var mu sync.Mutex

semaphore := make(chan struct{}, maxConcurrent)
for chunkStart := req.StartBlock; chunkStart < req.EndBlock; chunkStart += chunk {
    chunkEnd := chunkStart + chunk - 1
    if chunkEnd > req.EndBlock {
        chunkEnd = req.EndBlock
    }

    wg.Add(1) 

    go func(start, end uint64) {
        defer wg.Done() 
        semaphore <- struct{}{}
        defer func() { <-semaphore }() 

        log.Printf("Goroutine processing chunk %d to %d", start, end)

        // 1. FETCH logs for this chunk
        chunkLogs, err := GetTransferEvents(client, req.TokenAddress, start, end)
        if err != nil {
            log.Printf("Failed to get logs for chunk %d to %d: %v", start, end, err)
            return
        }

        // 2. PARSE logs into transactions
        var chunkTransactions []models.TokenTransaction
        var chunkResponses []TransactionResponse

        for _, vLog := range chunkLogs {
            from, to, value, err := ParseTransferLog(vLog)
            if err != nil {
                log.Printf("Failed to parse log: %v", err)
                continue
            }

            transaction := models.TokenTransaction{
                TxHash:       vLog.TxHash.Hex(),
                TokenAddress: req.TokenAddress,
                FromAddress:  from.Hex(),
                ToAddress:    to.Hex(),
                Value:        value.String(),
                BlockNumber:  vLog.BlockNumber,
                BlockHash:    vLog.BlockHash.Hex(),
                LogIndex:     vLog.Index,
                Timestamp:    time.Now(),
            }

            chunkTransactions = append(chunkTransactions, transaction)

            transactionResponse := TransactionResponse{
                TxHash:       transaction.TxHash,
                TokenAddress: transaction.TokenAddress,
                FromAddress:  transaction.FromAddress,
                ToAddress:    transaction.ToAddress,
                Value:        transaction.Value,
                BlockNumber:  transaction.BlockNumber,
                BlockHash:    transaction.BlockHash,
                LogIndex:     transaction.LogIndex,
                Timestamp:    transaction.Timestamp.Format(time.RFC3339),
            }
            chunkResponses = append(chunkResponses, transactionResponse)
        }

        // 3. STORE to database
        if len(chunkTransactions) > 0 {
            if err := db.SaveTransactions(chunkTransactions); err != nil {
                log.Printf("Failed to save transactions for chunk %d-%d: %v", start, end, err)
                return
            }
        }
        mu.Lock() 
        allTransactions = append(allTransactions, chunkTransactions...)
        allResponses = append(allResponses, chunkResponses...)
        mu.Unlock() 

        log.Printf("Chunk %d-%d completed: %d transactions", start, end, len(chunkTransactions))

    }(chunkStart, chunkEnd) 
}

log.Printf("Waiting for all %d chunks to complete...", (req.EndBlock-req.StartBlock+chunk-1)/chunk)
wg.Wait()
log.Printf("All chunks completed! Total: %d transactions", len(allTransactions))

transactions := allTransactions
transactionResponses := allResponses

	
	response := APIResponse{
		Success: true,
		Message: fmt.Sprintf("Successfully monitored %d transactions", len(transactions)),
		// Message: fmt.Sprintf("Monitoring started for token %s from block %d to %d", req.TokenAddress, req.StartBlock, req.EndBlock),
		Data:    transactionResponses,
		Count:   len(transactions),
	}

	json.NewEncoder(w).Encode(response)
}

func getTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100 
	offset := 0  

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	transactions, err := db.GetTransactions(limit, offset)
	if err != nil {
		log.Printf("Failed to get transactions: %v", err)
		http.Error(w, "Failed to get transactions", http.StatusInternalServerError)
		return
	}

	var responses []TransactionResponse
	for _, tx := range transactions {
		response := TransactionResponse{
			TxHash:       tx.TxHash,
			TokenAddress: tx.TokenAddress,
			FromAddress:  tx.FromAddress,
			ToAddress:    tx.ToAddress,
			Value:        tx.Value,
			BlockNumber:  tx.BlockNumber,
			BlockHash:    tx.BlockHash,
			LogIndex:     tx.LogIndex,
			Timestamp:    tx.Timestamp.Format(time.RFC3339),
		}
		responses = append(responses, response)
	}

	response := APIResponse{
		Success: true,
		Data:    responses,
		Count:   len(responses),
	}

	json.NewEncoder(w).Encode(response)
}

func getTransactionsByTokenHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	tokenAddress := vars["tokenAddress"]

	if tokenAddress == "" {
		http.Error(w, "Token address is required", http.StatusBadRequest)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	transactions, err := db.GetTransactionsByToken(tokenAddress, limit, offset)
	if err != nil {
		log.Printf("Failed to get transactions for token %s: %v", tokenAddress, err)
		http.Error(w, "Failed to get transactions", http.StatusInternalServerError)
		return
	}

	var responses []TransactionResponse
	for _, tx := range transactions {
		response := TransactionResponse{
			TxHash:       tx.TxHash,
			TokenAddress: tx.TokenAddress,
			FromAddress:  tx.FromAddress,
			ToAddress:    tx.ToAddress,
			Value:        tx.Value,
			BlockNumber:  tx.BlockNumber,
			BlockHash:    tx.BlockHash,
			LogIndex:     tx.LogIndex,
			Timestamp:    tx.Timestamp.Format(time.RFC3339),
		}
		responses = append(responses, response)
	}

	response := APIResponse{
		Success: true,
		Data:    responses,
		Count:   len(responses),
	}

	json.NewEncoder(w).Encode(response)
}

func getTransactionCountHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	tokenAddress := r.URL.Query().Get("token_address")

	var count int64
	var err error

	if tokenAddress != "" {
		count, err = db.GetTransactionCountByToken(tokenAddress)
	} else {
		count, err = db.GetTotalTransactionCount()
	}
	log.Printf("DEBUG: Count query result: count=%d, err=%v", count, err)
	if err != nil {
		log.Printf("Failed to get transaction count: %v", err)
		http.Error(w, "Failed to get transaction count", http.StatusInternalServerError)
		return
	}

	response := APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"count": count,
		},
	}

	json.NewEncoder(w).Encode(response)
}

func GetTransferEvents(client *ethclient.Client, tokenAddress string, startBlock, endBlock uint64) ([]types.Log, error) {
	log.Printf("DEBUG: About to call FilterLogs with token: %s, blocks: %d-%d", tokenAddress, startBlock, endBlock)

	transferEventSignHash := common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")

	query := ethereum.FilterQuery{
		FromBlock: big.NewInt(int64(startBlock)),
		ToBlock:   big.NewInt(int64(endBlock)),
		Addresses: []common.Address{common.HexToAddress(tokenAddress)},
		Topics:    [][]common.Hash{{transferEventSignHash}},
	}

	log.Printf("DEBUG: FilterQuery created, calling client.FilterLogs...")
	logs, err := client.FilterLogs(context.Background(), query)
	log.Printf("DEBUG: FilterLogs completed")

	return logs, err
}

func getTransactionsByWalletHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	walletAddress := vars["walletAddress"]

	if walletAddress == "" {
		http.Error(w, "Wallet address is required", http.StatusBadRequest)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100 
	offset := 0 

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	transactions, err := db.GetTransactionsByWallet(walletAddress, limit, offset)
	if err != nil {
		log.Printf("Failed to get transactions for wallet %s: %v", walletAddress, err)
		http.Error(w, "Failed to get transactions", http.StatusInternalServerError)
		return
	}

	var responses []TransactionResponse
	for _, tx := range transactions {
		response := TransactionResponse{
			TxHash:       tx.TxHash,
			TokenAddress: tx.TokenAddress,
			FromAddress:  tx.FromAddress,
			ToAddress:    tx.ToAddress,
			Value:        tx.Value,
			BlockNumber:  tx.BlockNumber,
			BlockHash:    tx.BlockHash,
			LogIndex:     tx.LogIndex,
			Timestamp:    tx.Timestamp.Format(time.RFC3339),
		}
		responses = append(responses, response)
	}

	response := APIResponse{
		Success: true,
		Data:    responses,
		Count:   len(responses),
	}

	json.NewEncoder(w).Encode(response)
}

func getWalletBalanceHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-Type", "application/json")

	vars := mux.Vars(r)

	walletAddress := vars["walletAddress"]
	if walletAddress == "" {
		http.Error(w, "Wallet address requied", http.StatusBadRequest)
		return
	}

	tokenAddress := vars["tokenAddress"]
	if tokenAddress == "" {
		http.Error(w, "Token address required", http.StatusBadRequest)
		return
	}

	balance, err := db.GetWalletBalance(walletAddress, tokenAddress)
	if err != nil {
		log.Printf("failed to get wallet balance for %s: %v", walletAddress, err)
		http.Error(w, "failed to get wallet balance", http.StatusInternalServerError)
		return
	}

	balanceResponse := BalanceResponse{
		WalletAddress: walletAddress,
		TokenAddress:  tokenAddress,
		Balance:       balance,
	}

	response := APIResponse{
		Success: true,
		Data:    balanceResponse,
	}

	json.NewEncoder(w).Encode(response)

}
