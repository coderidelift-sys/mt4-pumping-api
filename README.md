# MT4 Pumping API

A **Go-based MT4 Pumping API** that connects to **MetaTrader 4 (MT4)**, retrieves **real-time price and order updates**, and stores them in **Redis (Valkey)**. This project enables efficient data streaming for financial applications.

## 🚀 Features
- ✅ **Connects to MT4** using `mtmanapi`
- ✅ **Real-time price data streaming**
- ✅ **Real-time order updates (new orders, modifications, closures)**
- ✅ **Stores data in Redis (Valkey)**
- ✅ **Graceful shutdown handling**
- ✅ **Configuration via `.env` file**

---

## 📦 Installation

### **1. Clone the repository**
```sh
git clone https://gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api.git
cd mt4-pumping-api
```

### **2. Install dependencies**
Ensure you have Go installed (`go version` should return `go1.20+` or later).

```sh
go mod tidy
```

### **3. Set up `.env` configuration**
Create a `.env` file in the project root and configure your settings:

```ini
PLATFORM=MT4
SERVER_NAME=MyBroker
SERVER=broker.server.com
LOGIN=123456
PASSWORD=my_secure_password

REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

---

## 🏃‍♂️ Running the Application

### **Start the application**
```sh
go run main.go
```

### **Expected output:**
```
✅ Connected to Valkey successfully
Connected to MT4
Logged into MT4
MT4 Price & Order Pumping API is running
```

---

## 🛠 Project Structure

```
mt4-pumping-api/
│── internal/
│   ├── config/        # Configuration loader
│   ├── mt/            # MT4 Manager & Pump Receiver
│   ├── valkey/        # Redis (Valkey) client
│── pkg/
│   ├── logger/        # Custom logging utilities
│── .env               # Environment variables
│── main.go            # Application entry point
│── go.mod             # Go module file
│── README.md          # Project documentation
```

---

## ⚙️ How It Works

1. **Loads environment variables** from `.env`.
2. **Connects to Redis (Valkey)** to store real-time data.
3. **Creates an MT4 Manager** and logs in.
4. **Starts the Pump Receiver**, fetching:
   - 📊 **Real-time price updates**
   - 📑 **Order updates** (new, modified, closed orders)
5. **Streams data** and stores it in Redis.
6. **Handles graceful shutdown** (SIGINT, SIGTERM).

---

## 🔄 Data Pumping

### **1️⃣ Price Updates**
- Retrieves **bid/ask prices** in real-time.
- Example data stored in Redis:
```json
{
  "t": 1710492334,
  "i": "EURUSD",
  "b": 1.08652,
  "a": 1.08663
}
```

### **2️⃣ Order Updates**
- Tracks **new orders, modifications, and closures**.
- Example data stored in Redis:
```json
{
  "e": "order_update",
  "t": "new",
  "d": {
    "order_id": 12345678,
    "type": 1,
    "price": 1.0850,
    "time": 1710492334,
    "volume": 100,
    "instrument": "EURUSD",
    "profit": 10.5,
    "sl": 1.0800,
    "tp": 1.0900,
    "comment": "Trade executed",
    "magic_number": 1001,
    "commission": -1.2,
    "swap": 0.5,
    "reason": 3
  }
}
```

---

## 🛑 Graceful Shutdown Handling

The app listens for **SIGINT** and **SIGTERM** to shut down cleanly:
```sh
Ctrl + C
```
Expected output:
```
Shutting down gracefully...
All goroutines stopped, exiting.
```

---

## 🔧 Troubleshooting

- **Failed to connect to MT4?**
  - Ensure MT4 is running and the server credentials are correct.
  - Check your `.env` settings.

- **Redis (Valkey) connection issues?**
  - Make sure Redis is running (`redis-cli ping` should return `PONG`).
  - Verify `REDIS_HOST` and `REDIS_PORT` in `.env`.

- **Error loading `.env` file?**
  - Ensure you have a valid `.env` file in the project root.

---

## 📜 License
This project is licensed under the **MIT License**.

---

## ✉️ Contact
For support, reach out via [GitLab Issues](https://gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/issues).

---

🚀 **Happy coding!**
