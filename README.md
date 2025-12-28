# Gin MetaMask Authentication Middleware

A complete implementation of MetaMask (Web3) authentication for Go Gin framework using JWT tokens with pluggable storage backends.

## Features

- **MetaMask Authentication**: Signature-based authentication using Ethereum wallets
- **JWT Tokens**: Stateless authentication with JSON Web Tokens
- **Pluggable Storage**: Interface-based storage with multiple backends
  - In-memory storage (default - perfect for development/testing)
  - Database storage (PostgreSQL or MySQL - for production)
- **Clean Architecture**: Repository pattern with dependency injection
- **Secure**: Implements EIP-191 signature verification
- **Simple API**: Easy-to-use authentication endpoints
- **Highly Testable**: Mock storage implementations for unit testing

## Architecture

### Authentication Flow

1. **Challenge Request**: Client requests a nonce for their Ethereum address
   - `POST /auth/challenge` with `{"address": "0x..."}`
   - Server generates and stores a random nonce (expires in 5 minutes)
   - Returns nonce and message to sign

2. **Signature Verification**: Client signs the message with MetaMask and sends signature
   - `POST /auth/verify` with `{"address": "0x...", "signature": "0x..."}`
   - Server verifies the signature matches the address
   - Creates/finds user and returns JWT token

3. **Protected Routes**: Client includes JWT in subsequent requests
   - `Authorization: Bearer <token>` header
   - Middleware validates token and attaches user to context

## Project Structure

```
gin-auth-metamask/
├── main.go                    # Server entry point with storage initialization
├── config/
│   └── config.go             # Configuration management
├── store/
│   ├── interface.go          # UserStore & NonceStore interfaces
│   ├── db_user.go            # Database UserStore implementation
│   ├── db_nonce.go           # Database NonceStore implementation
│   ├── memory_user.go        # In-memory UserStore implementation
│   └── memory_nonce.go       # In-memory NonceStore implementation
├── database/
│   └── db.go                 # Database initialization (for DB storage)
├── models/
│   ├── user.go               # User model
│   └── nonce.go              # Nonce model
├── handlers/
│   └── auth.go               # Challenge & verify endpoints
├── middleware/
│   └── auth.go               # JWT authentication middleware
└── utils/
    ├── crypto.go             # Signature verification
    └── jwt.go                # JWT generation/validation
```

### Storage Architecture

The application uses the **repository pattern** with interfaces for storage operations:

- **`UserStore` Interface**: Defines operations for user management (Create, FindByAddress, Update, Delete)
- **`NonceStore` Interface**: Defines operations for nonce management (Create, FindByAddress, Delete, DeleteExpired)

**Implementations:**
- **Database Store**: Uses GORM for PostgreSQL/MySQL persistence
- **Memory Store**: Thread-safe in-memory storage with automatic nonce cleanup

**Benefits:**
- Easy to swap storage backends without changing business logic
- Simple to mock for unit testing
- Clear separation of concerns
- Future-proof for adding Redis, MongoDB, or other backends

## Setup

### 1. Quick Start (In-Memory Storage)

The easiest way to get started is using in-memory storage (default):

```bash
# No database required!
go run main.go
```

The server will start on port 8080 with in-memory storage.

### 2. Production Setup (Database Storage)

For persistent storage, configure a database:

**PostgreSQL:**
```bash
createdb metamask_auth
```

**MySQL:**
```bash
mysql -u root -p -e "CREATE DATABASE metamask_auth;"
```

### 3. Configuration

Copy the example environment file:
```bash
cp .env.example .env
```

Edit `.env` to configure storage type and other settings:

**For In-Memory Storage (Development):**
```env
STORAGE_TYPE=memory
JWT_SECRET=your-secret-key-change-in-production
PORT=8080
```

**For Database Storage (Production):**
```env
STORAGE_TYPE=database
DB_DRIVER=postgres
DATABASE_URL=host=localhost user=postgres password=postgres dbname=metamask_auth port=5432 sslmode=disable
JWT_SECRET=your-secret-key-change-in-production
PORT=8080
```

### 4. Run the Server

```bash
go run main.go
```

The server will:
- Connect to the database
- Auto-migrate tables (users, nonces)
- Start listening on port 8080

## API Reference

### Public Endpoints

#### POST /auth/challenge

Request a nonce for authentication.

**Request:**
```json
{
  "address": "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb"
}
```

**Response:**
```json
{
  "nonce": "a1b2c3d4...",
  "message": "Sign this message to authenticate with your wallet:\n\nNonce: a1b2c3d4..."
}
```

#### POST /auth/verify

Verify signature and get JWT token.

**Request:**
```json
{
  "address": "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
  "signature": "0x123456..."
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "ethereum_address": "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

### Protected Endpoints

Include JWT token in Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

#### GET /api/profile

Get authenticated user profile.

**Response:**
```json
{
  "message": "This is a protected endpoint",
  "user": {
    "ethereum_address": "0x742d35cc6634c0532925a3b844bc9e7595f0beb",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

#### GET /api/dashboard

Example dashboard endpoint.

**Response:**
```json
{
  "message": "Welcome to your dashboard",
  "address": "0x742d35cc6634c0532925a3b844bc9e7595f0beb"
}
```

## Usage Example

### Frontend (JavaScript/TypeScript)

```javascript
import { ethers } from 'ethers';

// 1. Get wallet address
const provider = new ethers.BrowserProvider(window.ethereum);
const signer = await provider.getSigner();
const address = await signer.getAddress();

// 2. Request challenge
const challengeRes = await fetch('http://localhost:8080/auth/challenge', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ address })
});
const { message } = await challengeRes.json();

// 3. Sign message with MetaMask
const signature = await signer.signMessage(message);

// 4. Verify signature and get token
const verifyRes = await fetch('http://localhost:8080/auth/verify', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ address, signature })
});
const { token } = await verifyRes.json();

// 5. Use token for protected requests
const profileRes = await fetch('http://localhost:8080/api/profile', {
  headers: { 'Authorization': `Bearer ${token}` }
});
const profile = await profileRes.json();
console.log(profile);
```

### cURL Examples

```bash
# 1. Request challenge
curl -X POST http://localhost:8080/auth/challenge \
  -H "Content-Type: application/json" \
  -d '{"address":"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb"}'

# 2. Verify signature (use real signature from MetaMask)
curl -X POST http://localhost:8080/auth/verify \
  -H "Content-Type: application/json" \
  -d '{"address":"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb","signature":"0x..."}'

# 3. Access protected endpoint
curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer <your-jwt-token>"
```

## Security Considerations

1. **JWT Secret**: Use a strong, random secret in production (set via `JWT_SECRET` env var)
2. **HTTPS**: Always use HTTPS in production to protect tokens in transit
3. **Token Expiration**: Tokens expire after 24 hours (configurable in config/config.go)
4. **Nonce Expiration**: Challenge nonces expire after 5 minutes
5. **Address Validation**: Ethereum addresses are validated and normalized
6. **Database Security**: Use strong database credentials and restrict access

## Extending the Middleware

### Implementing Custom Storage Backends

You can easily implement custom storage backends (Redis, MongoDB, etc.) by implementing the store interfaces:

```go
// Example: Redis-based UserStore
type RedisUserStore struct {
    client *redis.Client
}

func (s *RedisUserStore) FindByAddress(address string) (*models.User, error) {
    // Implement using Redis commands
}

func (s *RedisUserStore) Create(user *models.User) error {
    // Implement using Redis commands
}

// ... implement other methods
```

Then in `main.go`:
```go
case "redis":
    redisClient := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
    userStore = NewRedisUserStore(redisClient)
    nonceStore = NewRedisNonceStore(redisClient)
```

### Adding Custom User Fields

Edit `models/user.go` to add more fields:

```go
type User struct {
    EthereumAddress string    `gorm:"primaryKey" json:"ethereum_address"`
    Username        string    `json:"username"`
    Email           string    `json:"email"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}
```

### Creating Additional Protected Routes

In `main.go`, add routes to the protected group:

```go
protected.GET("/my-endpoint", func(c *gin.Context) {
    user, _ := middleware.GetUser(c)
    // Your logic here
    c.JSON(200, gin.H{"user": user})
})
```

### Using the Middleware in Other Handlers

```go
import "gin-auth-metamask/middleware"

func MyHandler(c *gin.Context) {
    user, exists := middleware.GetUser(c)
    if !exists {
        c.JSON(500, gin.H{"error": "User not found"})
        return
    }

    // Use user.EthereumAddress, etc.
}
```

### Using Stores in Custom Handlers

If you need direct storage access in your handlers, pass stores via dependency injection:

```go
type MyHandler struct {
    userStore  store.UserStore
    nonceStore store.NonceStore
}

func NewMyHandler(userStore store.UserStore, nonceStore store.NonceStore) *MyHandler {
    return &MyHandler{
        userStore:  userStore,
        nonceStore: nonceStore,
    }
}

func (h *MyHandler) UpdateUser(c *gin.Context) {
    user, _ := middleware.GetUser(c)

    // Update user in store
    user.Username = c.PostForm("username")
    if err := h.userStore.Update(user); err != nil {
        c.JSON(500, gin.H{"error": "Failed to update user"})
        return
    }

    c.JSON(200, gin.H{"user": user})
}
```

## Dependencies

- **gin-gonic/gin**: Web framework
- **ethereum/go-ethereum**: Ethereum utilities and signature verification
- **golang-jwt/jwt/v5**: JWT implementation
- **gorm.io/gorm**: ORM for database operations
- **gorm.io/driver/postgres** or **gorm.io/driver/mysql**: Database drivers

## License

MIT
