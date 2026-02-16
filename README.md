# Go Token Bucket Rate Limiter

A lightweight, thread-safe HTTP rate limiter middleware written in Go. It implements the **Token Bucket algorithm** to handle traffic bursts while maintaining a steady processing rate.

## 🚀 Features

* **Per-IP Limiting:** Tracks and limits requests independently for every unique IP address.
* **Token Bucket Algorithm:** Allows for temporary bursts of traffic while enforcing a long-term average rate.
* **Thread Safe:** Uses `sync.Mutex` to ensure safe concurrent access in high-throughput environments.
* **Middleware Pattern:** Easily plugs into any standard `http.ServeMux`.

## 🛠 Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/go-rate-limiter.git
   ```

2. Navigate to the directory:
   ```bash
   cd go-rate-limiter
   ```

## ⚡ Usage

Run the server:

```bash
go run main.go
```

The server will start on port `8080`.

### Configuration

You can adjust the rate limits in `main.go` inside the `getlimiter` function:

```go
// newRL(maxTokens, refillRate)
// Example: Burst of 3 requests, refilling at 0.05 tokens/sec
limiter = newRL(3, 0.05) 
```

## 🧠 How it Works

1. **Buckets:** Each IP address is assigned a "bucket" of tokens.
2. **Consumption:** Every request consumes 1 token.
3. **Refill:** Tokens are added back to the bucket over time based on the `refillrate`.
4. **Rejection:** If the bucket is empty, the server responds with `429 Too Many Requests`.

## 📝 License

MIT

---

## 🚀 Git Commands to Push

Once you have created your files, follow these commands to push it to GitHub.

1. **Initialize Git:**
   ```bash
   git init
   ```

2. **Stage and Commit:**
   ```bash
   git add .
   git commit -m "Initial commit: Token bucket rate limiter implementation"
   ```

3. **Push to GitHub:**
   * Go to GitHub.com and create a new **Empty Repository** (do not add a README/License there, as you just made them locally).
   * Run the commands GitHub gives you:
   ```bash
   git branch -M main
   git remote add origin https://github.com/yourusername/go-rate-limiter.git
   git push -u origin main
   ```

## 💡 A Note for Future Improvements

Your code is solid, but there is one thing to watch out for in a production environment: **Memory Leaks**.

Currently, your `limiters` map grows forever. If 1,000,000 unique IPs hit your server, you store 1,000,000 structs in memory and never delete them.

**Future fix:** You could add a background goroutine that runs every few minutes to clean up inactive limiters (e.g., IPs that haven't made a request in the last hour).
