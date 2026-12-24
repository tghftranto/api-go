# Go REST API

A RESTful API built with **Golang and MySQL**, featuring RSA-based client authentication, JWT access tokens, refresh token rotation, and HMAC-SHA512 request signature verification.

## Features

- **Client Authentication** — RSA-SHA256 digital signature verification.
- **JWT Authentication** — RS256-signed access tokens.
- **Refresh Token Rotation** — Secure refresh token generation, hashing, validation, and rotation.
- **Request Signature Verification** — HMAC-SHA512 validation.
- **IP Whitelisting** — Restricts API access based on configured client IP addresses.
- **Timestamp Validation** — Validates request timestamps.
- **API Logging** — Records API request and response information.
- **Layered Architecture** — Controller, Service, Repository, and DTO separation.
- **Database Integration** — MySQL using Go's `database/sql`.

## Tech Stack

| Technology | Version / Library |
|---|---|
| Language | Go 1.27.4 |
| Database | MySQL |
| Router | httprouter v1.3.0 |
| MySQL Driver | go-sql-driver/mysql v1.11.0 |
| JWT | golang-jwt/jwt/v5 v5.4.0 |
| Environment | godotenv v1.5.1 |
| Cryptography | golang.org/x/crypto v0.61.0 |

## Project Structure

```text
api-go/
├── config/
├── controller/
├── database/
│   └── porto.sql
├── dto/
├── helper/
├── interfaces/
├── middleware/
├── model/
├── repository/
├── service/
├── storage/
│   ├── client_key/
│   └── server_key/
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── main.go
```

## Architecture

The application uses a layered architecture to separate responsibilities between HTTP handling, business logic, and database operations.

```mermaid
flowchart TD
    A[API Client / Postman] --> B[HTTP Router - httprouter]
    B --> C[Middleware Layer]
    C --> D[Controller Layer]
    D --> E[Service Layer]
    E --> F[Repository Layer]
    F --> G[(MySQL Database)]

    D --> H[DTO]
    E --> I[Helper Functions]
    C --> I

    subgraph Application
        C
        D
        E
        F
        H
        I
    end
```

## Authentication Flow

The authentication process uses RSA-SHA256 to verify client identity before issuing JWT access tokens and refresh tokens.

```mermaid
flowchart TD
    A[API Client] --> B[POST /api/auth]
    B --> C[Logging Middleware]
    C --> D[IP Whitelist Validation]
    D --> E[Timestamp Validation]
    E --> F[RSA Signature Verification]
    F --> G[Auth Controller]
    G --> H[Auth Service]
    H --> I[Validate Username and Password]
    I --> J[Retrieve Client Public Key]
    J --> K[Generate JWT Access Token]
    K --> L[Generate Refresh Token]
    L --> M[Hash Refresh Token]
    M --> N[(MySQL Database)]
    N --> O[Return Tokens to Client]
```

**Authentication Flow Overview:**
- Validates client identity using RSA-SHA256.
- Validates username and password.
- Generates JWT access and refresh tokens.
- Stores the refresh token as a hash.

## Refresh Token Flow

The refresh token endpoint supports token renewal using a valid refresh token. The access token may be expired, but its signature and required claims are still validated.

```mermaid
flowchart TD
    A[API Client] --> B[POST /api/refresh_token]
    B --> C[Logging Middleware]
    C --> D[Client Validation]
    D --> E[IP Whitelist Validation]
    E --> F[Timestamp Validation]
    F --> G[JWT Signature and HMAC Verification]
    G --> H[Refresh Token Controller]
    H --> I[Refresh Token Service]
    I --> J[Hash Refresh Token]
    J --> K[(Find Refresh Token in Database)]
    K --> L{Token Valid?}
    L -->|No| M[Reject Request]
    L -->|Yes| N[Validate Client and User]
    N --> O[Revoke Old Refresh Token]
    O --> P[Generate New Access Token]
    P --> Q[Generate New Refresh Token]
    Q --> R[Store New Refresh Token Hash]
    R --> S[(MySQL Database)]
    S --> T[Return New Tokens]
```

## API Endpoints

Base URL:

```text
http://localhost:8080
```

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/auth` | Authenticate client and user |
| POST | `/api/refresh_token` | Refresh access token |
| GET | `/api/province/get_all` | Retrieve all provinces |

### 1. Authentication

**POST** `/api/auth`

Request headers:

| Header | Description |
|---|---|
| `X-CLIENT-KEY` | Client key identifier (`kid`) |
| `X-TIMESTAMP` | ISO-8601 timestamp |
| `X-SIGNATURE` | Base64 RSA-SHA256 signature |

Request body:

```json
{
  "Username": "your_username",
  "Password": "your_password"
}
```

Signature generation:

```text
StringToSign = kid + "|" + X-TIMESTAMP

X-SIGNATURE = Base64(
    RSA-SHA256(ClientPrivateKey, StringToSign)
)
```

Successful response contains:

- Access token
- Token type
- Access token expiration
- Refresh token
- Refresh token expiration

### 2. Refresh Token

**POST** `/api/refresh_token`

Request headers:

| Header | Description |
|---|---|
| `Authorization` | Bearer access token |
| `X-PARTNER-ID` | Partner/client identifier |
| `CHANNEL-ID` | Client channel identifier |
| `X-TIMESTAMP` | ISO-8601 timestamp |
| `X-SIGNATURE` | Base64 HMAC-SHA512 signature |

Request body:

```json
{
  "Refresh_token": "your_refresh_token"
}
```

The endpoint validates the refresh token and issues a new access token and refresh token.

The refresh flow supports an expired access token while still validating its signature and other required claims.

### 3. Get All Provinces

**GET** `/api/province/get_all`

Request headers:

| Header | Description |
|---|---|
| `Authorization` | Bearer access token |
| `X-PARTNER-ID` | Partner/client identifier |
| `CHANNEL-ID` | Client channel identifier |
| `X-TIMESTAMP` | ISO-8601 timestamp |
| `X-SIGNATURE` | Base64 HMAC-SHA512 signature |

Returns a list of provinces.

Province response fields:

- `Kode_provinsi`
- `Nama_provinsi`
- `Is_active`

## Request Signature

This API uses **HMAC-SHA512** to verify the integrity and authenticity of incoming API requests.

The signature is generated using a client secret and a canonical StringToSign.

### Signature Generation Process

The client must perform the following steps:

**1. Get the HTTP Method**

Use the HTTP method of the request in uppercase.

Example:

```text
POST
```

**2. Get the Relative URL**

Use the request path without the domain or query parameters.

Example:

```text
/api/refresh_token
```

**3. Get the Access Token**

Extract the access token from the Authorization header.

Example:

```http
Authorization: Bearer YOUR_ACCESS_TOKEN
```

Use the token value without the `Bearer ` prefix.

**4. Generate the Request Body Hash**

For requests containing a JSON body:

- Minify the JSON body by removing unnecessary whitespace.
- Calculate its SHA256 hash.
- Convert the resulting hash into a lowercase hexadecimal string.

Example:

```json
{
    "Refresh_token": "YOUR_REFRESH_TOKEN"
}
```

Minified JSON:

```json
{"Refresh_token":"YOUR_REFRESH_TOKEN"}
```

For requests without a body, such as GET requests, use an empty string as the input for SHA256.

**5. Get the Timestamp**

Use the request timestamp in ISO-8601 format.

Example:

```text
2026-12-24T10:30:00+07:00
```

**6. Construct the StringToSign**

Combine all values using a colon (`:`) separator:

```text
HTTPMethod:RelativeUrl:AccessToken:Lowercase(HexEncode(SHA-256(MinifyJson(RequestBody)))):Timestamp
```

Example:

```text
POST:/api/refresh_token:YOUR_ACCESS_TOKEN:BODY_HASH:2026-12-24T10:30:00+07:00
```

**7. Generate HMAC-SHA512**

Use the client's secret key as the HMAC key and the StringToSign as the message.

```text
HMAC = HMAC-SHA512(ClientSecret, StringToSign)
```

**8. Encode the Signature**

Encode the resulting HMAC bytes using Base64.

```text
X-SIGNATURE = Base64(HMAC)
```

### Signature Verification

The server performs the same signature generation process using the stored client secret.

The received signature is verified against the server-generated HMAC signature.

If the signature does not match, the request is rejected.

## Response Format

Successful response:

```json
{
  "StatusCode": "OK",
  "Message": "Success",
  "Data": {}
}
```

Error response:

```json
{
  "StatusCode": "Bad Request",
  "Message": "Format request tidak valid",
  "Data": null
}
```

The actual HTTP status code is also returned in the HTTP response.

## Installation and Configuration

### Prerequisites

- Go 1.27.4 or compatible version.
- MySQL.
- Git.
- RSA key pairs for the authentication process.

### 1. Clone Repository

```bash
git clone https://github.com/tghftranto/api-go.git
cd api-go
```

### 2. Restore Database

The database backup is available at:

```text
database/porto.sql
```

Create the database and import the SQL backup using MySQL. Check the dump for its database creation statements before choosing the import command.

Example:

```sql
CREATE DATABASE porto;
```

Windows CMD example, if the dump does not already select or create its database:

```bash
mysql -u root -p porto < database/porto.sql
```

### 3. Configure Environment Variables

Copy `.env.example` to `.env`:

```bash
copy .env.example .env
```

Update the configuration according to your local environment:

```env
DB_PORTO_HOST=localhost
DB_PORTO_PORT=3306
DB_PORTO_USER=root
DB_PORTO_PASSWORD=your_database_password
DB_PORTO_NAME=porto

CLIENT_PUBLIC_KEY_PATH=./storage/client_key/

SERVER_PRIVATE_KEY_PATH=./storage/server_key/private_key.pem
SERVER_PUBLIC_KEY_PATH=./storage/server_key/public_key.pem
```

### 4. Configure RSA Keys

Provide the required RSA key files in the configured storage locations.

- Client public keys must correspond to the client keys registered in the database.
- The server private key is used to sign JWTs.
- The server public key is used to verify JWTs.

**Important:** Key files are not included in this repository. Never commit production private keys or real client secrets.

### 4. Create Storage Directories

Create the required storage directories:

```cmd
mkdir storage
mkdir storage\client_key
mkdir storage\client_private
mkdir storage\server_key
```

Directory structure:

```text
storage/
├── client_key/
├── client_private/
└── server_key/
```

### 5. Generate RSA Key Pairs

The following commands demonstrate how to generate RSA key pairs using OpenSSL.

**Generate Client Private Key:**

```bash
openssl genpkey -algorithm RSA -out storage/client_private/client_private.pem -pkeyopt rsa_keygen_bits:2048
```

**Generate Client Public Key:**

```bash
openssl pkey -in storage/client_private/client_private.pem -pubout -out storage/client_key/client_public.pem
```

**Generate Server Private Key:**

```bash
openssl genpkey -algorithm RSA -out storage/server_key/private_key.pem -pkeyopt rsa_keygen_bits:2048
```

**Generate Server Public Key:**

```bash
openssl pkey -in storage/server_key/private_key.pem -pubout -out storage/server_key/public_key.pem
```

**Key Management Notes:**

- Client private keys are used to generate authentication signatures.
- Client public keys are used by the server to verify client signatures.
- Server private keys are used to sign JWT access tokens.
- Server public keys are used to verify JWT signatures.
- Never upload private keys or production credentials to GitHub.
- Register the client public key path in the database according to the client key configuration.

**Note:** The generated keys are intended for development and testing purposes only.

### 5. Install Dependencies

```bash
go mod download
```

### 6. Run the API

```bash
go run main.go
```

The API server will listen on:

```text
http://localhost:8080
```

you can test the API with collection in postman directory

## Security Considerations

- Store credentials in environment variables.
- Never expose private keys or client secrets.
- Refresh tokens are stored as hashes.
- Validate request signatures and timestamps.
- Apply IP whitelist restrictions.
- Use HTTPS in production environments.

## Author

**Teguh Fitrianto**

GitHub: [@tghftranto](https://github.com/tghftranto)

## License

No license has been specified yet. All rights reserved by the repository owner unless a license is added.