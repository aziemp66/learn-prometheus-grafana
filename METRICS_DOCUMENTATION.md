# Payment Service - Prometheus Metrics Documentation

This document describes all Prometheus metrics exposed by the Payment Service at the `/metrics` endpoint.

## HTTP-Level Metrics (RED Metrics)

These metrics are automatically collected by the Prometheus middleware for all HTTP requests.

### `http_requests_total`
**Type:** Counter  
**Labels:** `method`, `path`, `status`  
**Description:** Total number of HTTP requests processed, labeled by HTTP method, path, and status code.

**Example queries:**
```promql
# Request rate per second
rate(http_requests_total[5m])

# Error rate (5xx responses)
rate(http_requests_total{status=~"5.."}[5m])

# Success rate
rate(http_requests_total{status=~"2.."}[5m]) / rate(http_requests_total[5m])
```

### `http_request_duration_seconds`
**Type:** Histogram  
**Labels:** `method`, `path`  
**Buckets:** Exponential buckets from 10ms to ~10s  
**Description:** Histogram of HTTP request latency in seconds.

**Example queries:**
```promql
# 95th percentile latency
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# 50th percentile (median) latency
histogram_quantile(0.50, rate(http_request_duration_seconds_bucket[5m]))

# Average latency
rate(http_request_duration_seconds_sum[5m]) / rate(http_request_duration_seconds_count[5m])
```

---

## Business-Level Metrics (Handler Specific)

### Payment Processing Metrics

#### `payment_processing_total`
**Type:** Counter  
**Labels:** `status` (`success`, `failed_validation`, `failed_processing`)  
**Description:** Total number of payment processing attempts, segmented by outcome status.

**Example queries:**
```promql
# Payment processing rate by status
rate(payment_processing_total[5m])

# Success rate
rate(payment_processing_total{status="success"}[5m]) / rate(payment_processing_total[5m])

# Validation failure rate
rate(payment_processing_total{status="failed_validation"}[5m])
```

#### `payment_processing_duration_seconds`
**Type:** Histogram  
**Labels:** `status` (`success`, `failed_validation`, `failed_processing`)  
**Buckets:** Exponential buckets from 10ms to ~10s  
**Description:** Duration of payment processing operations, segmented by outcome.

**Example queries:**
```promql
# 95th percentile processing time for successful payments
histogram_quantile(0.95, rate(payment_processing_duration_seconds_bucket{status="success"}[5m]))

# Average processing duration by status
rate(payment_processing_duration_seconds_sum[5m]) / rate(payment_processing_duration_seconds_count[5m])
```

### Payment Status Check Metrics

#### `payment_status_check_total`
**Type:** Counter  
**Labels:** `result` (`found`, `not_found`)  
**Description:** Total number of payment status checks, labeled by whether the payment was found.

**Example queries:**
```promql
# Status check rate
rate(payment_status_check_total[5m])

# Not found rate
rate(payment_status_check_total{result="not_found"}[5m])

# Found vs not found ratio
rate(payment_status_check_total{result="found"}[5m]) / rate(payment_status_check_total[5m])
```

#### `payment_status_check_duration_seconds`
**Type:** Histogram  
**Buckets:** Exponential buckets from 1ms to ~1s  
**Description:** Duration of payment status check operations.

**Example queries:**
```promql
# 99th percentile status check latency
histogram_quantile(0.99, rate(payment_status_check_duration_seconds_bucket[5m]))

# Average status check duration
rate(payment_status_check_duration_seconds_sum[5m]) / rate(payment_status_check_duration_seconds_count[5m])
```

### Payment Amount Distribution

#### `payment_amount_total`
**Type:** Histogram  
**Buckets:** `[10, 50, 100, 500, 1000, 5000, 10000, 50000]`  
**Description:** Distribution of payment amounts processed (in currency units).

**Example queries:**
```promql
# 95th percentile payment amount
histogram_quantile(0.95, rate(payment_amount_total_bucket[5m]))

# Average payment amount
rate(payment_amount_total_sum[5m]) / rate(payment_amount_total_count[5m])

# Count of payments in different amount ranges
rate(payment_amount_total_bucket[5m])
```

---

## Handler Coverage

### ✅ ProcessPayment (`POST /api/v1/process`)
**Metrics tracked:**
- HTTP request count and duration (via middleware)
- Payment processing attempts and duration (by status)
- Payment amount distribution

**Business outcomes measured:**
- Successful processing
- Validation failures (bad request)
- Processing failures (internal errors)

### ✅ GetStatus (`GET /api/v1/status/:id`)
**Metrics tracked:**
- HTTP request count and duration (via middleware)
- Status check attempts and duration
- Found vs not found ratio

**Business outcomes measured:**
- Payment found
- Payment not found

---

## Grafana Dashboard Recommendations

### RED Dashboard for HTTP
1. **Rate:** `rate(http_requests_total[5m])`
2. **Errors:** `rate(http_requests_total{status=~"5.."}[5m])`
3. **Duration:** `histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))`

### Business Metrics Dashboard
1. **Payment Success Rate:** `rate(payment_processing_total{status="success"}[5m]) / rate(payment_processing_total[5m])`
2. **Payment Processing Latency:** `histogram_quantile(0.95, rate(payment_processing_duration_seconds_bucket{status="success"}[5m]))`
3. **Average Payment Amount:** `rate(payment_amount_total_sum[5m]) / rate(payment_amount_total_count[5m])`
4. **Status Check Hit Rate:** `rate(payment_status_check_total{result="found"}[5m]) / rate(payment_status_check_total[5m])`

---

## Testing Metrics

To verify metrics are working:

1. **Start the service:**
   ```bash
   ./payment-service
   ```

2. **Check metrics endpoint:**
   ```bash
   curl http://localhost:8080/metrics
   ```

3. **Generate some traffic:**
   ```bash
   # Process a payment
   curl -X POST http://localhost:8080/api/v1/process \
     -H "Content-Type: application/json" \
     -d '{"amount": 100, "currency": "USD", "customer_id": "cust123"}'
   
   # Check status
   curl http://localhost:8080/api/v1/status/some-id
   ```

4. **Run k6 tests:**
   ```bash
   k6 run k6-scripts/smoke_test.js
   k6 run k6-scripts/load_test.js
   k6 run k6-scripts/stress_test.js
   ```

5. **Verify in Prometheus:**
   - Navigate to Prometheus UI (usually http://localhost:9090)
   - Use the queries above to visualize metrics
