# 🔌 Hush Saklar

[![Go Version](https://img.shields.io/github/go-mod/go-version/USERNAME/hush_saklar)](https://golang.org)
[![License](https://img.shields.io/github/license/USERNAME/hush_saklar)](LICENSE)
[![Status](https://img.shields.io/badge/status-active-success.svg)]()

**Hush Saklar** is a minimalist yet powerful IoT relay control system built with **Go (Golang)**. Specifically designed to run on Raspberry Pi, this project allows you to control electrical devices via GPIO through a modern web interface or direct API integration.

---

## ✨ Key Features

- 🚀 **High Performance:** Built with Go and the Fiber framework for ultra-low latency.
- 📱 **Modern Web UI:** A clean, responsive interface for direct control from any browser.
- 🔗 **RESTful API:** Easily integrate with other systems (Home Assistant, Tasker, etc.) via API endpoints.
- ⚙️ **YAML Configurable:** Simple GPIO pinout and server configuration via the `config.yaml` file.
- 📊 **Real-time Status:** Instant synchronization of switch states.

## 🛠️ Tech Stack

- **Backend:** [Go](https://golang.org) (Fiber Framework)
- **Frontend:** HTML5, Vanilla CSS, JavaScript (ES6+)
- **Hardware Interaction:** Raspberry Pi GPIO
- **Logging:** Go-Logger Sync

## 📦 System Requirements

1.  **Hardware:**
    - Raspberry Pi (Any model with GPIO headers).
    - Relay Module (1-4 Channels recommended).
2.  **Software:**
    - Go 1.21+ (for compiling from source).
    - Linux OS (required for `/dev/gpiomem` access).

## 🚀 Installation & Usage

### 1. Clone the Repository
```bash
git clone https://github.com/USERNAME/hush_saklar.git
cd hush_saklar
```

### 2. Configure Pinout
Edit the `config.yaml` file to match the GPIO pins you are using on your Raspberry Pi:

```yaml
base_url: "0.0.0.0:3000"
pinout:
  relay1: 17
  relay2: 26
  relay3: 22
  relay4: 23
```

### 3. Run the Application
```bash
# Compile and Run
go run main.go
```

## 📡 API Documentation

### Set State
Changes the relay state (ON/OFF).

- **URL:** `/api/v1/state`
- **Method:** `POST`
- **Payload:**
  ```json
  { "state": true }
  ```

### Get Status
Retrieves the current relay state.

- **URL:** `/api/v1/status`
- **Method:** `GET`
- **Response:**
  ```json
  { "status": true }
  ```

## 🔌 Hardware Wiring (Default Pinout)

| Component | GPIO Pin (BCM) |
| :--- | :--- |
| Relay 1 | 17 |
| Relay 2 | 26 |
| Relay 3 | 22 |
| Relay 4 | 23 |

---

## 🤝 Contributing

Contributions are always welcome! Feel free to open an Issue or submit a Pull Request if you have ideas for new features or bug fixes.

## 📄 License

This project is licensed under the [MIT License](LICENSE).

---
Made with ❤️ by [Your Name]
