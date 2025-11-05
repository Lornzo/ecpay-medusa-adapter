# ecpay-medusa-adapter
綠界金流-medusajs轉換器

## Goal
- 解決medusajs callback/webhook 沒有辦法處理form-data requet的問題
  - 原理：把綠界金流callback的form-data轉成json後，丟回去給medusa.js

## build
```
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t a6288678/ecpay-medusa-adapter:v1.0.0 \
  -t a6288678/ecpay-medusa-adapter:latest \
  --push \
  -f .Dockerfile .
```