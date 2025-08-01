# ERC20 Token Monitor API

A robust Go REST API that monitors ERC20 token transfer events on the Ethereum blockchain and stores them in a PostgreSQL database. The API provides comprehensive endpoints to monitor token transfers, query stored transaction data, retrieve wallet transaction history, and calculate wallet balances.

## 🚀 Features

- **RESTful API** for monitoring ERC20 token transfer events
- **PostgreSQL database storage** with automatic migration
- **Environment-based configuration** for easy deployment
- **Batch processing** for optimal performance
- **Pagination support** for large datasets
- **Health check endpoint** for monitoring
- **Transaction filtering** by token address and wallet
- **Wallet transaction history** for any Ethereum address
- **Balance calculation** for wallet-token combinations
- **Transaction counting** for analytics
- **Comprehensive error handling** and logging

## 📋 Prerequisites

- **Go 1.23.5** or higher
- **PostgreSQL 12** or higher
- **Infura account** (or other Ethereum node provider)
- **Ethereum network access** (mainnet/testnet)

## 🛠️ Setup & Installation

### 1. Clone and Install Dependencies

```bash
git clone <your-repo-url>
cd tokenTrans2
go mod tidy
```

### 2. Database Setup

Create a PostgreSQL database:

```sql
CREATE DATABASE erc20_monitor;
CREATE USER erc20_user WITH PASSWORD 'your_secure_password';
GRANT ALL PRIVILEGES ON DATABASE erc20_monitor TO erc20_user;
```

### 3. Environment Configuration

Create a `.env` file or set environment variables:

```bash
# Database Configuration
export DB_HOST=localhost
export DB_USER=erc20_user
export DB_PASSWORD=your_secure_password
export DB_NAME=erc20_monitor
export DB_PORT=5432

# Ethereum Configuration
export INFURA_URL=https://mainnet.infura.io/v3/YOUR_INFURA_PROJECT_ID
export TOKEN_ADDRESS=0xdAC17F958D2ee523a2206206994597C13D831ec7  # USDT example
export START_BLOCK=23001764
export END_BLOCK=23001766

# Server Configuration
export PORT=8080
```

### 4. Run the API Server

```bash
go run .
```

The API will start on port 8080 (or the port specified in the PORT environment variable).

## 📊 Database Schema

### TokenTransaction Table
```sql
CREATE TABLE token_transactions (
    id BIGSERIAL PRIMARY KEY,
    tx_hash VARCHAR(66) NOT NULL,
    token_address VARCHAR(42) NOT NULL,
    from_address VARCHAR(42) NOT NULL,
    to_address VARCHAR(42) NOT NULL,
    value TEXT NOT NULL,
    block_number BIGINT NOT NULL,
    block_hash VARCHAR(66) NOT NULL,
    log_index INTEGER NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);
```

### Token Table
```sql
CREATE TABLE tokens (
    id BIGSERIAL PRIMARY KEY,
    address VARCHAR(42) UNIQUE NOT NULL,
    name VARCHAR(100),
    symbol VARCHAR(20),
    decimals SMALLINT,
    total_supply TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

## 🔌 API Endpoints

### Health Check
```bash
GET /api/check
```
**Response:**
```json
{
  "success": true,
  "message": "API is running"
}
```

### Monitor Token Transfers
```bash
POST /api/monitor
```
**Request Body:**
```json
{
  "token_address": "0xdAC17F958D2ee523a2206206994597C13D831ec7",
  "start_block": 23001764,
  "end_block": 23001766
}
```
**Response:**
```json
{
  "success": true,
  "message": "Successfully monitored 5 transactions",
  "data": [
    {
      "tx_hash": "0x...",
      "token_address": "0xdAC17F958D2ee523a2206206994597C13D831ec7",
      "from_address": "0x...",
      "to_address": "0x...",
      "value": "1000000000",
      "block_number": 23001765,
      "block_hash": "0x...",
      "log_index": 0,
      "timestamp": "2024-01-15T10:30:00Z"
    }
  ],
  "count": 5
}
```

### Get All Transactions
```bash
GET /api/transactions?limit=10&offset=0
```

### Get Transaction Count
```bash
GET /api/transactions/count?token_address=0xdAC17F958D2ee523a2206206994597C13D831ec7
```

### Get Transactions by Token
```bash
GET /api/transactions/{tokenAddress}?limit=10&offset=0
```

### Get Wallet Transaction History
```bash
GET /api/wallet/{walletAddress}/transactions?limit=10&offset=0
```

### Get Wallet Balance
```bash
GET /api/wallet/{walletAddress}/balance/{tokenAddress}
```
**Response:**
```json
{
  "success": true,
  "data": {
    "wallet_address": "0x...",
    "token_address": "0xdAC17F958D2ee523a2206206994597C13D831ec7",
    "balance": "5000000000"
  }
}
```

## 🧪 Testing Examples

### Monitor USDT Transfers
```bash
curl -X POST http://localhost:8080/api/monitor \
  -H "Content-Type: application/json" \
  -d '{
    "token_address": "0xdAC17F958D2ee523a2206206994597C13D831ec7",
    "start_block": 23001764,
    "end_block": 23001766
  }'
```

### Get Recent Transactions
```bash
curl "http://localhost:8080/api/transactions?limit=5&offset=0"
```

### Check Wallet History
```bash
curl "http://localhost:8080/api/wallet/0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6/transactions?limit=10"
```

### Get Wallet Balance
```bash
curl "http://localhost:8080/api/wallet/0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6/balance/0xdAC17F958D2ee523a2206206994597C13D831ec7"
```

## ⚙️ Configuration

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `DB_HOST` | PostgreSQL host | localhost | No |
| `DB_USER` | Database username | postgres | No |
| `DB_PASSWORD` | Database password | 0105 | No |
| `DB_NAME` | Database name | erc20_monitor | No |
| `DB_PORT` | Database port | 5432 | No |
| `INFURA_URL` | Infura endpoint URL | - | **Yes** |
| `TOKEN_ADDRESS` | Default token to monitor | USDT | No |
| `START_BLOCK` | Default start block | 23001764 | No |
| `END_BLOCK` | Default end block | 23001766 | No |
| `PORT` | API server port | 8080 | No |

## 🔧 Development

### Project Structure
```
tokenTrans2/
├── main.go              # Main application entry point
├── config.go            # Configuration management
├── database/
│   └── connection.go    # Database operations
├── models/
│   └── transaction.go   # Data models
├── go.mod              # Go module dependencies
├── go.sum              # Dependency checksums
└── README.md           # This file
```

### Key Dependencies
- **go-ethereum v1.16.1** - Ethereum blockchain interaction
- **gorm.io/gorm v1.30.1** - Database ORM
- **gorm.io/driver/postgres v1.6.0** - PostgreSQL driver
- **github.com/gorilla/mux v1.8.1** - HTTP router

## 🚨 Troubleshooting

### Common Issues

**1. Database Connection Failed**
```bash
# Check PostgreSQL is running
sudo systemctl status postgresql

# Verify connection details
psql -h localhost -U erc20_user -d erc20_monitor
```

**2. Infura Connection Issues**
```bash
# Verify your Infura URL
curl -X POST -H "Content-Type: application/json" \
  --data '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}' \
  https://mainnet.infura.io/v3/YOUR_PROJECT_ID
```

**3. Invalid Token Address**
- Ensure the token address is a valid ERC20 contract
- Check if the contract has Transfer events
- Verify the address format (0x...)

**4. Block Range Too Large**
- Limit block ranges to reasonable sizes (e.g., 1000 blocks)
- Consider pagination for large datasets
- Monitor API rate limits

### Performance Tips

1. **Use appropriate block ranges** - Don't query too many blocks at once
2. **Implement caching** - Cache frequently accessed data
3. **Database indexing** - Ensure proper indexes on query fields
4. **Batch operations** - Use batch inserts for multiple transactions
5. **Connection pooling** - Configure database connection pools

## 🔒 Security Considerations

- Store sensitive data in environment variables
- Use HTTPS in production
- Implement rate limiting for API endpoints
- Validate all input parameters
- Use prepared statements (handled by GORM)
- Regular security updates for dependencies

## 📈 Monitoring & Logging

The application includes comprehensive logging:
- Database connection status
- API request/response logging
- Error tracking and debugging
- Transaction processing metrics

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Submit a pull request


**Note**: This API is designed for monitoring and querying ERC20 token transfers. For production use, consider implementing additional security measures, rate limiting, and comprehensive testing. 