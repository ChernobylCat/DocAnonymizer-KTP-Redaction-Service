# DocAnonymizer

> **Privacy-first KTP Redaction Service** - Secure API for automatically detecting and redacting sensitive information (NIK, Signatures) from Indonesian ID cards.

---

DocAnonymizer is a microservices-based system designed to strip Personally Identifiable Information (PII) from KTP images. It uses a Go gateway for API management and a Python-based ML inference service for detection.

## 🏗 Architecture

- **Gateway (Go)**: Handles API requests, validation, and rate limiting.
- **Inference Service (Python)**: Uses Computer Vision/ML to detect NIK regions and signatures, returning bounding boxes or redacted images.

## 🛠 Tech Stack

### Gateway
- **Language**  : Go
- **Framework** : Standard Library / Net HTTP

### Inference
- **Language**  : Python
- **Libraries** : OpenCV, PyTorch/TensorFlow (implied), NumPy

## 🚀 Getting Started

### 1. Start Services
```bash
docker-compose up -d
```

### 2. Manual Start

**Gateway:**
```bash
cd gateway
go run main.go
```

**Inference:**
```bash
cd inference
pip install -r requirements.txt
python main.py
```

## 🔌 API

**Redact Image:**
`POST /v1/redact`
- Input: Multipart form-data (`image`)
- Output: Redacted image file

## 📄 License
MIT
