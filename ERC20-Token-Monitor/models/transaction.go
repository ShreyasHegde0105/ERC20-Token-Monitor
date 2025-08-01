package models

import (
    "time"
    "gorm.io/gorm"
    // "fmt"
)

type TokenTransaction struct {
    ID           uint           `gorm:"primaryKey" json:"id"`
    TxHash       string         `json:"tx_hash"`
    TokenAddress string         `json:"token_address"`
    FromAddress  string         `json:"from_address"`
    ToAddress    string         `json:"to_address"`
    Value        string         `gorm:"type:text" json:"value"` // Store as string to handle big numbers
    BlockNumber  uint64         `gorm:"index" json:"block_number"`
    BlockHash    string         `gorm:"size:66" json:"block_hash"`
    LogIndex     uint           `json:"log_index"`
    Timestamp    time.Time      `json:"timestamp"`
    CreatedAt    time.Time      `json:"created_at"`
    UpdatedAt    time.Time      `json:"updated_at"`
    DeletedAt    gorm.DeletedAt `json:"-"`
}

type Token struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    Address     string    `gorm:"size:42" json:"address"`
    Name        string    `gorm:"size:100" json:"name"`
    Symbol      string    `gorm:"size:20" json:"symbol"`
    Decimals    uint8     `json:"decimals"`
    TotalSupply string    `gorm:"type:text" json:"total_supply"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type GetBlockResponse struct {
    BaseFeePerGas       string        `json:"baseFeePerGas"`
    BlobGasUsed         string        `json:"blobGasUsed"`
    Difficulty          string        `json:"difficulty"`
    ExcessBlobGas       string        `json:"excessBlobGas"`
    ExtraData           string        `json:"extraData"`
    GasLimit            string        `json:"gasLimit"`
    GasUsed             string        `json:"gasUsed"`
    Hash                string        `json:"hash"`
    LogsBloom           string        `json:"logsBloom"`
    Miner               string        `json:"miner"`
    MixHash             string        `json:"mixHash"`
    Nonce               string        `json:"nonce"`
    Number              string        `json:"number"`
    ParentBeaconBlockRoot string      `json:"parentBeaconBlockRoot"`
    ParentHash          string        `json:"parentHash"`
    ReceiptsRoot        string        `json:"receiptsRoot"`
    RequestsHash        string        `json:"requestsHash"`
    Sha3Uncles          string        `json:"sha3Uncles"`
    Size                string        `json:"size"`
    StateRoot           string        `json:"stateRoot"`
    Timestamp           string        `json:"timestamp"`
    Transactions        []Transaction `json:"transactions"`
}

type Transaction struct {
    AccessList           []AccessItem `json:"accessList"`
    BlockHash            string       `json:"blockHash"`
    BlockNumber          string       `json:"blockNumber"`
    ChainID              string       `json:"chainId"`
    From                 string       `json:"from"`
    Gas                  string       `json:"gas"`
    GasPrice             string       `json:"gasPrice"`
    Hash                 string       `json:"hash"`
    Input                string       `json:"input"`
    MaxFeePerGas         string       `json:"maxFeePerGas"`
    MaxPriorityFeePerGas string       `json:"maxPriorityFeePerGas"`
    Nonce                string       `json:"nonce"`
    R                    string       `json:"r"`
    S                    string       `json:"s"`
    To                   string       `json:"to"`
    TransactionIndex     string       `json:"transactionIndex"`
    Type                 string       `json:"type"`
    V                    string       `json:"v"`
    Value                string       `json:"value"`
    YParity              string       `json:"yParity"`
}

type AccessItem struct {
    Address     string   `json:"address"`
    StorageKeys []string `json:"storageKeys"`
}

type WalletBalance struct {
    ID           uint   `gorm:"primaryKey" json:"id"`
    WalletAddress string `json:"wallet_address" gorm:"not null"`
    TokenAddress  string `json:"token_address" gorm:"not null"`
    Balance      string `gorm:"type:text" json:"balance"`
}
